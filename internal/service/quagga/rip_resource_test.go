package quagga_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has RIP and FRR disabled with OPNsense's defaults; the last
// step puts those back and CheckDestroy switches both off even when a step
// fails.
func TestAccQuaggaRIPResource(t *testing.T) {
	quaggaPreCheck(t)
	restore := acctest.SnapshotSettings(t, "quagga/rip/get", "quagga/rip/set", "quagga/service/reconfigure")

	pairs := acctest.DataSourcePairs("opnsense_quagga_rip", "default_metric", "enabled", "networks.#", "passive_interfaces.#", "redistribute.#", "version")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableFRR("rip")),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_quagga_rip" "test" {}`,
				ResourceName:       "opnsense_quagga_rip.test",
				ImportState:        true,
				ImportStateId:      "quagga_rip",
				ImportStatePersist: true,
			},
			{
				Config: testAccQuaggaRIPConfig(true, 2, `["192.0.2.0/24", "198.51.100.0/24"]`, `["lo0"]`, `["connected", "static"]`, 5),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_rip.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_quagga_rip.test", "networks.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_quagga_rip.test", "passive_interfaces.*", "lo0"),
					resource.TestCheckTypeSetElemAttr("opnsense_quagga_rip.test", "redistribute.*", "static"),
					resource.TestCheckResourceAttr("opnsense_quagga_rip.test", "default_metric", "5"),
					pairs,
					testAccCheckFRRRunningConfig("router rip", "network 198.51.100.0/24", "passive-interface lo0", "redistribute connected", "default-metric 5"),
				),
			},
			{
				Config: testAccQuaggaRIPConfig(false, 2, `[]`, `[]`, `[]`, -1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_rip.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_quagga_rip.test", "networks.#", "0"),
					resource.TestCheckResourceAttr("opnsense_quagga_rip.test", "redistribute.#", "0"),
					resource.TestCheckResourceAttr("opnsense_quagga_rip.test", "default_metric", "-1"),
					pairs,
				),
			},
		},
	})
}

func TestAccQuaggaRIPResource_CreateBlocked(t *testing.T) {
	quaggaPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_quagga_rip" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccQuaggaRIPConfig(enabled bool, version int, networks, passive, redistribute string, metric int) string {
	// FRR runs while RIP is enabled and stops before RIP is disabled.
	frr, dep := testAccFRREnabledConfig("opnsense_quagga_rip.test"), ""
	if !enabled {
		frr, dep = testAccFRRDisabledConfig, testAccFRRDisabledDependsOn
	}
	return frr + fmt.Sprintf(`
resource "opnsense_quagga_rip" "test" {
  enabled            = %[1]t
  version            = %[2]d
  networks           = %[3]s
  passive_interfaces = %[4]s
  redistribute       = %[5]s
  default_metric     = %[6]d
  %[7]s
}

data "opnsense_quagga_rip" "test" {
  depends_on = [opnsense_quagga_rip.test]
}
`, enabled, version, networks, passive, redistribute, metric, dep)
}
