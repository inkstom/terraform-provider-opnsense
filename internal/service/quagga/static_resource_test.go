package quagga_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has staticd and FRR disabled; the last step switches both off
// again and CheckDestroy does so even when a step fails.
func TestAccQuaggaStaticResource(t *testing.T) {
	quaggaPreCheck(t)
	restore := acctest.SnapshotSettings(t, "quagga/static/get", "quagga/static/set", "quagga/service/reconfigure")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableFRR("static")),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_quagga_static" "test" {}`,
				ResourceName:       "opnsense_quagga_static.test",
				ImportState:        true,
				ImportStateId:      "quagga_static",
				ImportStatePersist: true,
			},
			{
				Config: testAccQuaggaStaticConfig(true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_static.test", "enabled", "true"),
					acctest.DataSourcePairs("opnsense_quagga_static", "enabled"),
					testAccCheckFRRRunningConfig(),
				),
			},
			{
				Config: testAccQuaggaStaticConfig(false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_static.test", "enabled", "false"),
					acctest.DataSourcePairs("opnsense_quagga_static", "enabled"),
				),
			},
		},
	})
}

func TestAccQuaggaStaticResource_CreateBlocked(t *testing.T) {
	quaggaPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_quagga_static" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

// FRR runs while staticd is enabled and stops before staticd is disabled.
func testAccQuaggaStaticConfig(enabled bool) string {
	frr, dep := testAccFRREnabledConfig("opnsense_quagga_static.test"), ""
	if !enabled {
		frr, dep = testAccFRRDisabledConfig, testAccFRRDisabledDependsOn
	}
	return frr + fmt.Sprintf(`
resource "opnsense_quagga_static" "test" {
  enabled = %t
  %s
}

data "opnsense_quagga_static" "test" {
  depends_on = [opnsense_quagga_static.test]
}
`, enabled, dep)
}
