package lldpd_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has lldpd disabled with the plugin's defaults; the last step
// puts those back. The middle step starts lldpd on the spare NIC vtnet1 only
// (never the management NIC) and asks it for its neighbor table.
func TestAccLldpdSettingsResource(t *testing.T) {
	lldpdPreCheck(t)
	restore := acctest.SnapshotSettings(t, "lldpd/general/get", "lldpd/general/set", "lldpd/service/reconfigure")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableLldpd),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_lldpd_settings" "test" {}`,
				ResourceName:       "opnsense_lldpd_settings.test",
				ImportState:        true,
				ImportStateId:      "lldpd_settings",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_lldpd_settings" "test" {
  enabled           = true
  cdp               = true
  fdp               = true
  edp               = true
  sonmp             = true
  agentx            = false
  interface_pattern = "vtnet1"
}

data "opnsense_lldpd_settings" "test" {
  depends_on = [opnsense_lldpd_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_lldpd_settings.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_lldpd_settings.test", "cdp", "true"),
					resource.TestCheckResourceAttr("opnsense_lldpd_settings.test", "fdp", "true"),
					resource.TestCheckResourceAttr("opnsense_lldpd_settings.test", "edp", "true"),
					resource.TestCheckResourceAttr("opnsense_lldpd_settings.test", "sonmp", "true"),
					resource.TestCheckResourceAttr("opnsense_lldpd_settings.test", "agentx", "false"),
					resource.TestCheckResourceAttr("opnsense_lldpd_settings.test", "interface_pattern", "vtnet1"),
					acctest.DataSourcePairs("opnsense_lldpd_settings"),
					testAccCheckLldpdStatus("running"),
					testAccCheckLldpdNeighbors,
				),
			},
			{
				Config: `
resource "opnsense_lldpd_settings" "test" {
  enabled           = false
  cdp               = false
  fdp               = false
  edp               = false
  sonmp             = false
  agentx            = true
  interface_pattern = ""
}

data "opnsense_lldpd_settings" "test" {
  depends_on = [opnsense_lldpd_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_lldpd_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_lldpd_settings.test", "agentx", "true"),
					resource.TestCheckResourceAttr("opnsense_lldpd_settings.test", "interface_pattern", ""),
					acctest.DataSourcePairs("opnsense_lldpd_settings"),
					testAccCheckLldpdStatus("disabled"),
				),
			},
			{
				Config: `
resource "opnsense_lldpd_settings" "test" {
  agentx = false
}
`,
				Check: resource.TestCheckResourceAttr("opnsense_lldpd_settings.test", "agentx", "false"),
			},
		},
	})
}

func TestAccLldpdSettingsResource_CreateBlocked(t *testing.T) {
	lldpdPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_lldpd_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
