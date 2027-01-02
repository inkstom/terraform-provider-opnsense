package tailscale_test

import (
	"fmt"
	"net/http"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func tailscalePreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-tailscale", "/api/tailscale/settings/get")
}

// testAccCheckTailscaleDisabled proves the reconfigure left Tailscale off: the
// tests never enable it, so it never contacts a control server.
func testAccCheckTailscaleDisabled(*terraform.State) error {
	var res map[string]any
	err := acctest.API(http.MethodGet, "tailscale/service/status", nil, &res)
	if err != nil {
		return err
	}
	if res["status"] != "disabled" {
		return fmt.Errorf("tailscale status is %v, want disabled", res["status"])
	}
	return nil
}

// testAccDisableTailscale switches Tailscale off in case a failed step left it
// on: destroying a singleton only drops it from state.
func testAccDisableTailscale(*terraform.State) error {
	body := map[string]any{"settings": map[string]string{"enabled": "0"}}
	if err := acctest.API(http.MethodPost, "tailscale/settings/set", body, nil); err != nil {
		return err
	}
	err := acctest.API(http.MethodPost, "tailscale/service/reconfigure", map[string]any{}, nil)
	return err
}

// dsPairs pairs id and every attribute in the data source's state with the resource.
func dsPairs(typ string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		d := "data." + typ + ".test"
		ds, ok := s.RootModule().Resources[d]
		if !ok {
			return fmt.Errorf("%s not found in state", d)
		}
		keys := []string{"id"}
		for k := range ds.Primary.Attributes {
			if k != "%" {
				keys = append(keys, k)
			}
		}
		var checks []resource.TestCheckFunc
		for _, k := range keys {
			checks = append(checks, resource.TestCheckResourceAttrPair(d, k, typ+".test", k))
		}
		return resource.ComposeAggregateTestCheckFunc(checks...)(s)
	}
}

func TestAccTailscaleSingletons_CreateBlocked(t *testing.T) {
	tailscalePreCheck(t)

	for _, typ := range []string{"opnsense_tailscale_settings", "opnsense_tailscale_authentication"} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      `resource "` + typ + `" "test" {}`,
					ExpectError: regexp.MustCompile("Import Required"),
				}},
			})
		})
	}
}
