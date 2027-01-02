package quagga_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has BFD and FRR disabled; the last step switches both off
// again and CheckDestroy does so even when a step fails.
func TestAccQuaggaBFDResource(t *testing.T) {
	quaggaPreCheck(t)
	restore := acctest.SnapshotSettings(t, "quagga/bfd/get", "quagga/bfd/set", "quagga/service/reconfigure")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableFRR("bfd")),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_quagga_bfd" "test" {}`,
				ResourceName:       "opnsense_quagga_bfd.test",
				ImportState:        true,
				ImportStateId:      "quagga_bfd",
				ImportStatePersist: true,
			},
			{
				Config: testAccQuaggaBFDConfig(true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bfd.test", "enabled", "true"),
					acctest.DataSourcePairs("opnsense_quagga_bfd", "enabled"),
					testAccCheckFRRRunningConfig(),
				),
			},
			{
				Config: testAccQuaggaBFDConfig(false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bfd.test", "enabled", "false"),
					acctest.DataSourcePairs("opnsense_quagga_bfd", "enabled"),
				),
			},
		},
	})
}

func TestAccQuaggaBFDResource_CreateBlocked(t *testing.T) {
	quaggaPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_quagga_bfd" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

// FRR runs while BFD is enabled and stops before BFD is disabled.
func testAccQuaggaBFDConfig(enabled bool) string {
	frr, dep := testAccFRREnabledConfig("opnsense_quagga_bfd.test"), ""
	if !enabled {
		frr, dep = testAccFRRDisabledConfig, testAccFRRDisabledDependsOn
	}
	return frr + fmt.Sprintf(`
resource "opnsense_quagga_bfd" "test" {
  enabled = %t
  %s
}

data "opnsense_quagga_bfd" "test" {
  depends_on = [opnsense_quagga_bfd.test]
}
`, enabled, dep)
}
