package ipsec_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has automatic VPN rules on and no passthrough networks; the
// last step puts that back.
func TestAccIpsecSettingsDataSource(t *testing.T) {
	config := func(body string) string {
		return `
resource "opnsense_ipsec_settings" "test" {
  ` + body + `
}

data "opnsense_ipsec_settings" "test" {
  depends_on = [opnsense_ipsec_settings.test]
}
`
	}
	pairs := acctest.DataSourcePairs("opnsense_ipsec_settings", "disable_vpn_rules", "enabled", "local_group", "passthrough_networks.#", "prefer_old_sa", "user_sources.#")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_ipsec_settings" "test" {}`,
				ResourceName:       "opnsense_ipsec_settings.test",
				ImportState:        true,
				ImportStateId:      "ipsec_settings",
				ImportStatePersist: true,
			},
			{Config: config(`disable_vpn_rules    = true
  passthrough_networks = ["192.0.2.0/24", "198.51.100.0/24"]`), Check: pairs},
			{Config: config(`disable_vpn_rules    = false
  passthrough_networks = []`), Check: pairs},
		},
	})
}
