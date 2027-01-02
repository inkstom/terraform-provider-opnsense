package quagga_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Runs BFD with the peer, so bfdd renders it; CheckDestroy switches BFD and
// FRR off again.
func TestAccQuaggaBFDNeighborResource(t *testing.T) {
	quaggaPreCheck(t)

	pairs := acctest.DataSourcePairs("opnsense_quagga_bfd_neighbor", "description", "detect_multiplier", "enabled", "interface", "local_ip", "multi_hop", "peer_ip", "receive_interval", "transmit_interval")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccDisableFRR("bfd"),
		Steps: []resource.TestStep{
			{
				Config: testAccQuaggaBFDNeighborConfig(`
  description       = "tfacc-first"
  peer_ip           = "192.0.2.10"
  detect_multiplier = 5
  receive_interval  = 400
  transmit_interval = 500`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bfd_neighbor.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_quagga_bfd_neighbor.test", "peer_ip", "192.0.2.10"),
					resource.TestCheckResourceAttr("opnsense_quagga_bfd_neighbor.test", "detect_multiplier", "5"),
					resource.TestCheckResourceAttr("opnsense_quagga_bfd_neighbor.test", "multi_hop", "false"),
					resource.TestCheckResourceAttr("opnsense_quagga_bfd_neighbor.test", "interface", ""),
					pairs,
					testAccCheckFRRRunningConfig("peer 192.0.2.10", "detect-multiplier 5", "receive-interval 400", "transmit-interval 500"),
				),
			},
			{ResourceName: "opnsense_quagga_bfd_neighbor.test", ImportState: true, ImportStateVerify: true},
			{
				Config: testAccQuaggaBFDNeighborConfig(`
  enabled     = false
  description = "tfacc-second"
  peer_ip     = "192.0.2.11"
  multi_hop   = true
  local_ip    = "192.0.2.1"
  interface   = "lo0"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bfd_neighbor.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_quagga_bfd_neighbor.test", "multi_hop", "true"),
					resource.TestCheckResourceAttr("opnsense_quagga_bfd_neighbor.test", "local_ip", "192.0.2.1"),
					resource.TestCheckResourceAttr("opnsense_quagga_bfd_neighbor.test", "interface", "lo0"),
					resource.TestCheckResourceAttr("opnsense_quagga_bfd_neighbor.test", "detect_multiplier", "3"),
					resource.TestCheckResourceAttr("opnsense_quagga_bfd_neighbor.test", "receive_interval", "300"),
					pairs,
				),
			},
		},
	})
}

// Only the required attribute, so null-vs-"" diffs show up as a non-empty
// plan after apply. BFD stays off.
func TestAccQuaggaBFDNeighborResource_Minimal(t *testing.T) {
	quaggaPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `resource "opnsense_quagga_bfd_neighbor" "test" {
  peer_ip = "2001:db8::10"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bfd_neighbor.test", "description", ""),
					resource.TestCheckResourceAttr("opnsense_quagga_bfd_neighbor.test", "transmit_interval", "300"),
				),
			},
			{ResourceName: "opnsense_quagga_bfd_neighbor.test", ImportState: true, ImportStateVerify: true},
		},
	})
}

func testAccQuaggaBFDNeighborConfig(body string) string {
	return testAccFRREnabledConfig("opnsense_quagga_bfd.test") + fmt.Sprintf(`
import {
  to = opnsense_quagga_bfd.test
  id = "quagga_bfd"
}

resource "opnsense_quagga_bfd" "test" {
  enabled = true
}

resource "opnsense_quagga_bfd_neighbor" "test" {%s
}

data "opnsense_quagga_bfd_neighbor" "test" {
  id = opnsense_quagga_bfd_neighbor.test.id
}
`, body)
}
