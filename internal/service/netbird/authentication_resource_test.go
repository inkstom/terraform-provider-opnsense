package netbird_test

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// testAccCheckNetbirdSetupKeyPrefix checks the key OPNsense stored: the API
// never returns it, only a masked copy that keeps the first five characters.
func testAccCheckNetbirdSetupKeyPrefix(key string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var res map[string]any
		err := acctest.API(http.MethodGet, "netbird/authentication/get", nil, &res)
		if err != nil {
			return err
		}
		auth, _ := res["authentication"].(map[string]any)
		if auth["setupKey"] != "" {
			return fmt.Errorf("setupKey returned in plain text")
		}
		masked, _ := auth["%setupKey"].(string)
		if !strings.HasPrefix(masked, key[:5]) {
			return fmt.Errorf("stored setup key starts %q, want %q", masked, key[:5])
		}
		return nil
	}
}

// NetBird stays disabled and the provider never calls authentication/up, so the
// fake key is never used. OPNsense can't clear a stored setup key, so the fake
// key stays on the test VM; the management URL is restored.
func TestAccNetbirdAuthenticationResource(t *testing.T) {
	netbirdPreCheck(t)
	restore := acctest.SnapshotSettings(t, "netbird/authentication/get", "netbird/authentication/set", "")

	const r = "opnsense_netbird_authentication.test"
	// A random prefix so the masked check can't pass on a key from an earlier run.
	key := fmt.Sprintf("%08x-0000-4000-8000-000000000001", rand.Uint32())
	other := fmt.Sprintf("%08x-0000-4000-8000-000000000002", rand.Uint32())
	config := func(body string) string {
		return `
resource "opnsense_netbird_authentication" "test" {
` + body + `
}

data "opnsense_netbird_authentication" "test" {
  depends_on = [opnsense_netbird_authentication.test]
}
`
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_11_0)},
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableNetbird),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_netbird_authentication" "test" {}`,
				ResourceName:       r,
				ImportState:        true,
				ImportStateId:      "netbird_authentication",
				ImportStatePersist: true,
			},
			{
				Config: config(`
  management_url       = "https://192.0.2.20"
  setup_key_wo         = "` + key + `"
  setup_key_wo_version = 1
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "management_url", "https://192.0.2.20"),
					resource.TestCheckNoResourceAttr(r, "setup_key_wo"),
					resource.TestCheckResourceAttr(r, "setup_key_wo_version", "1"),
					testAccCheckNetbirdSetupKeyPrefix(key),
					acctest.DataSourcePairs("opnsense_netbird_authentication"),
					resource.TestCheckNoResourceAttr("data.opnsense_netbird_authentication.test", "setup_key_wo"),
					testAccCheckNetbirdDisabled,
				),
			},
			{
				// A new key without a version bump plans nothing.
				Config: config(`
  management_url       = "https://192.0.2.20"
  setup_key_wo         = "` + other + `"
  setup_key_wo_version = 1
`),
				PlanOnly: true,
			},
			{
				// Dropping the key sends "", which leaves the stored key alone.
				Config: config(`
  management_url = "https://api.netbird.io"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "management_url", "https://api.netbird.io"),
					resource.TestCheckNoResourceAttr(r, "setup_key_wo_version"),
					testAccCheckNetbirdSetupKeyPrefix(key),
					acctest.DataSourcePairs("opnsense_netbird_authentication"),
				),
			},
			{
				ResourceName:      r,
				ImportState:       true,
				ImportStateId:     "netbird_authentication",
				ImportStateVerify: true,
			},
		},
	})
}
