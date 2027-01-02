package quagga_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has OSPFv3 disabled with OPNsense's defaults; the last step
// puts those back. TestAccQuaggaOSPF6RunningConfig switches the daemon on.
func TestAccQuaggaOSPF6SettingsResource(t *testing.T) {
	quaggaPreCheck(t)
	restore := acctest.SnapshotSettings(t, "quagga/ospf6settings/get", "quagga/ospf6settings/set", "quagga/service/reconfigure")

	config := func(body string) string {
		return `
resource "opnsense_quagga_ospf6" "test" {
  ` + body + `
}

data "opnsense_quagga_ospf6" "test" {
  depends_on = [opnsense_quagga_ospf6.test]
}
`
	}
	pairs := acctest.DataSourcePairs("opnsense_quagga_ospf6", "carp_demote", "enabled", "originate", "originate_always", "originate_metric", "router_id")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             restore,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_quagga_ospf6" "test" {}`,
				ResourceName:       "opnsense_quagga_ospf6.test",
				ImportState:        true,
				ImportStateId:      "quagga_ospf6",
				ImportStatePersist: true,
			},
			{
				Config: config(`router_id        = "192.0.2.1"
  originate        = true
  originate_always = true
  originate_metric = 20`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_ospf6.test", "router_id", "192.0.2.1"),
					resource.TestCheckResourceAttr("opnsense_quagga_ospf6.test", "originate", "true"),
					resource.TestCheckResourceAttr("opnsense_quagga_ospf6.test", "originate_always", "true"),
					resource.TestCheckResourceAttr("opnsense_quagga_ospf6.test", "originate_metric", "20"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr("opnsense_quagga_ospf6.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_quagga_ospf6.test", "carp_demote", "false"),
					pairs,
				),
			},
			{ResourceName: "opnsense_quagga_ospf6.test", ImportState: true, ImportStateId: "quagga_ospf6", ImportStateVerify: true},
			{
				Config: config(`router_id        = ""
  originate        = false
  originate_always = false
  originate_metric = -1`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_ospf6.test", "router_id", ""),
					resource.TestCheckResourceAttr("opnsense_quagga_ospf6.test", "originate", "false"),
					resource.TestCheckResourceAttr("opnsense_quagga_ospf6.test", "originate_metric", "-1"),
					pairs,
				),
			},
		},
	})
}

func TestAccQuaggaOSPF6SettingsResource_CreateBlocked(t *testing.T) {
	quaggaPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_quagga_ospf6" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
