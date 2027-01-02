package quagga_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has FRR disabled with OPNsense's defaults; the last step puts
// them back and CheckDestroy switches FRR off even when a step fails.
func TestAccQuaggaGeneralResource(t *testing.T) {
	quaggaPreCheck(t)
	restore := acctest.SnapshotSettings(t, "quagga/general/get", "quagga/general/set", "quagga/service/reconfigure")

	pairs := acctest.DataSourcePairs("opnsense_quagga_settings", "carp_failover", "enabled", "firewall_rules", "log_level", "logging", "manual_config", "profile", "snmp_agentx")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableFRR()),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_quagga_settings" "test" {}`,
				ResourceName:       "opnsense_quagga_settings.test",
				ImportState:        true,
				ImportStateId:      "quagga_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccQuaggaGeneralConfig(true, "datacenter", "warnings"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_settings.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_quagga_settings.test", "profile", "datacenter"),
					resource.TestCheckResourceAttr("opnsense_quagga_settings.test", "log_level", "warnings"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr("opnsense_quagga_settings.test", "logging", "true"),
					resource.TestCheckResourceAttr("opnsense_quagga_settings.test", "firewall_rules", "true"),
					resource.TestCheckResourceAttr("opnsense_quagga_settings.test", "carp_failover", "false"),
					pairs,
					testAccCheckFRRRunningConfig("frr defaults datacenter", "log syslog warnings"),
				),
			},
			{
				Config: testAccQuaggaGeneralConfig(false, "traditional", "notifications"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_quagga_settings.test", "profile", "traditional"),
					resource.TestCheckResourceAttr("opnsense_quagga_settings.test", "log_level", "notifications"),
					pairs,
				),
			},
		},
	})
}

// manual_config is new in os-frr 2.x (OPNsense 26.7). FRR stays disabled.
func TestAccQuaggaGeneralResource_ManualConfig(t *testing.T) {
	quaggaPreCheck(t)
	acctest.MinVersionPreCheck(t, "26.7")
	restore := acctest.SnapshotSettings(t, "quagga/general/get", "quagga/general/set", "quagga/service/reconfigure")

	config := func(manual bool) string {
		return fmt.Sprintf(`
resource "opnsense_quagga_settings" "test" {
  enabled       = false
  manual_config = %t
}
`, manual)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableFRR()),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_quagga_settings" "test" {}`,
				ResourceName:       "opnsense_quagga_settings.test",
				ImportState:        true,
				ImportStateId:      "quagga_settings",
				ImportStatePersist: true,
			},
			{
				Config: config(true),
				Check:  resource.TestCheckResourceAttr("opnsense_quagga_settings.test", "manual_config", "true"),
			},
			{
				Config: config(false),
				Check:  resource.TestCheckResourceAttr("opnsense_quagga_settings.test", "manual_config", "false"),
			},
		},
	})
}

func TestAccQuaggaGeneralResource_CreateBlocked(t *testing.T) {
	quaggaPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_quagga_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccQuaggaGeneralConfig(enabled bool, profile, logLevel string) string {
	return fmt.Sprintf(`
resource "opnsense_quagga_settings" "test" {
  enabled   = %[1]t
  profile   = %[2]q
  log_level = %[3]q
}

data "opnsense_quagga_settings" "test" {
  depends_on = [opnsense_quagga_settings.test]
}
`, enabled, profile, logLevel)
}
