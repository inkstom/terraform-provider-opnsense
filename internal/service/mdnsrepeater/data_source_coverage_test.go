package mdnsrepeater_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM keeps the repeater disabled on wan with no blocklist; the last
// step puts that back.
func TestAccMdnsrepeaterSettingsDataSource_Pair(t *testing.T) {
	config := func(body string) string {
		return `
resource "opnsense_mdnsrepeater_settings" "test" {
  ` + body + `
}

data "opnsense_mdnsrepeater_settings" "test" {
  depends_on = [opnsense_mdnsrepeater_settings.test]
}
`
	}
	pairs := acctest.DataSourcePairs("opnsense_mdnsrepeater_settings", "blocklist.#", "enable_carp", "enabled", "interfaces.#")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PluginPreCheck(t, plugin, endpoint) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_mdnsrepeater_settings" "test" {}`,
				ResourceName:       "opnsense_mdnsrepeater_settings.test",
				ImportState:        true,
				ImportStateId:      "mdnsrepeater_settings",
				ImportStatePersist: true,
			},
			{Config: config(`enabled     = false
  enable_carp = true
  interfaces  = ["wan"]
  blocklist   = ["192.0.2.0/24", "198.51.100.10/32"]`), Check: pairs},
			{Config: config(`enabled     = false
  enable_carp = false
  interfaces  = ["wan"]
  blocklist   = []`), Check: pairs},
		},
	})
}
