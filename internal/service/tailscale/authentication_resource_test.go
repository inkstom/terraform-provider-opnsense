package tailscale_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Uses a fake key and a documentation-range login server with Tailscale
// disabled, then restores the plugin defaults the test VM has.
func TestAccTailscaleAuthenticationResource(t *testing.T) {
	tailscalePreCheck(t)
	restore := acctest.SnapshotSettings(t, "tailscale/authentication/get", "tailscale/authentication/set", "tailscale/service/reconfigure")

	const r = "opnsense_tailscale_authentication.test"
	config := func(body string) string {
		return `
resource "opnsense_tailscale_authentication" "test" {
` + body + `
}

data "opnsense_tailscale_authentication" "test" {
  depends_on = [opnsense_tailscale_authentication.test]
}
`
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableTailscale),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_tailscale_authentication" "test" {}`,
				ResourceName:       r,
				ImportState:        true,
				ImportStateId:      "tailscale_authentication",
				ImportStatePersist: true,
			},
			{
				Config: config(`
  login_server = "https://192.0.2.10"
  pre_auth_key = "tskey-auth-tfacc-fake"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "login_server", "https://192.0.2.10"),
					resource.TestCheckResourceAttr(r, "pre_auth_key", "tskey-auth-tfacc-fake"),
					acctest.DataSourcePairs("opnsense_tailscale_authentication"),
					testAccCheckTailscaleDisabled,
				),
			},
			{
				Config: config(`
  login_server = "https://controlplane.tailscale.com"
  pre_auth_key = ""
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "login_server", "https://controlplane.tailscale.com"),
					resource.TestCheckResourceAttr(r, "pre_auth_key", ""),
					acctest.DataSourcePairs("opnsense_tailscale_authentication"),
				),
			},
			{
				ResourceName:      r,
				ImportState:       true,
				ImportStateId:     "tailscale_authentication",
				ImportStateVerify: true,
			},
		},
	})
}
