package quagga_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has OSPF disabled with OPNsense's defaults (no router ID,
// reference cost or metric); the last step puts those back.
func TestAccQuaggaOSPFSettingsResource(t *testing.T) {
	quaggaPreCheck(t)
	restore := acctest.SnapshotSettings(t, "quagga/ospfsettings/get", "quagga/ospfsettings/set", "quagga/service/reconfigure")

	pairs := acctest.DataSourcePairs("opnsense_quagga_ospf", "carp_demote", "cost_reference", "enabled", "log_adjacency_changes", "originate", "originate_always", "originate_metric", "router_id")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             restore,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_quagga_ospf" "test" {}`,
				ResourceName:       "opnsense_quagga_ospf.test",
				ImportState:        true,
				ImportStateId:      "quagga_ospf",
				ImportStatePersist: true,
			},
			{
				Config: testAccQuaggaOSPFSettingsConfig("192.0.2.1", 1000, true, 100),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_ospf.test", "router_id", "192.0.2.1"),
					resource.TestCheckResourceAttr("opnsense_quagga_ospf.test", "cost_reference", "1000"),
					resource.TestCheckResourceAttr("opnsense_quagga_ospf.test", "log_adjacency_changes", "true"),
					resource.TestCheckResourceAttr("opnsense_quagga_ospf.test", "originate", "true"),
					resource.TestCheckResourceAttr("opnsense_quagga_ospf.test", "originate_metric", "100"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr("opnsense_quagga_ospf.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_quagga_ospf.test", "originate_always", "false"),
					pairs,
				),
			},
			{
				Config: testAccQuaggaOSPFSettingsConfig("", -1, false, -1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_ospf.test", "router_id", ""),
					resource.TestCheckResourceAttr("opnsense_quagga_ospf.test", "cost_reference", "-1"),
					resource.TestCheckResourceAttr("opnsense_quagga_ospf.test", "originate_metric", "-1"),
					pairs,
				),
			},
		},
	})
}

func TestAccQuaggaOSPFSettingsResource_CreateBlocked(t *testing.T) {
	quaggaPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_quagga_ospf" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccQuaggaOSPFSettingsConfig(routerID string, costReference int, flag bool, metric int) string {
	return fmt.Sprintf(`
resource "opnsense_quagga_ospf" "test" {
  router_id             = %[1]q
  cost_reference        = %[2]d
  log_adjacency_changes = %[3]t
  originate             = %[3]t
  originate_metric      = %[4]d
}

data "opnsense_quagga_ospf" "test" {
  depends_on = [opnsense_quagga_ospf.test]
}
`, routerID, costReference, flag, metric)
}
