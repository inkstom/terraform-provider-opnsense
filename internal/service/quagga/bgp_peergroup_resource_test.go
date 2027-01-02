package quagga_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Runs BGP (with the VM's existing AS number) so FRR renders the peer group;
// CheckDestroy switches BGP and FRR off again.
func TestAccQuaggaBGPPeerGroupResource(t *testing.T) {
	quaggaPreCheck(t)

	pg := "opnsense_quagga_bgp_peergroup.test"
	pairs := acctest.DataSourcePairs("opnsense_quagga_bgp_peergroup", "default_route", "enabled", "family.#", "listen_ranges.#", "name", "next_hop_self",
		"prefix_list_in", "prefix_list_out", "remote_as", "remote_as_mode", "route_map_in", "route_map_out", "update_source")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccDisableFRR("bgp"),
		Steps: []resource.TestStep{
			{
				Config: testAccQuaggaBGPPeerGroupConfig(`
  name            = "tfacc-pg"
  remote_as       = 64510
  family          = ["ipv4", "ipv6"]
  listen_ranges   = ["192.0.2.0/24", "2001:db8::/32"]
  next_hop_self   = true
  prefix_list_in  = opnsense_quagga_bgp_prefixlist.test.id
  route_map_out   = opnsense_quagga_bgp_routemap.test.id`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(pg, "enabled", "true"),
					resource.TestCheckResourceAttr(pg, "remote_as", "64510"),
					resource.TestCheckResourceAttr(pg, "remote_as_mode", ""),
					resource.TestCheckResourceAttr(pg, "family.#", "2"),
					resource.TestCheckTypeSetElemAttr(pg, "listen_ranges.*", "2001:db8::/32"),
					resource.TestCheckResourceAttr(pg, "next_hop_self", "true"),
					resource.TestCheckResourceAttrPair(pg, "prefix_list_in", "opnsense_quagga_bgp_prefixlist.test", "id"),
					resource.TestCheckResourceAttrPair(pg, "route_map_out", "opnsense_quagga_bgp_routemap.test", "id"),
					pairs,
					testAccCheckFRRRunningConfig("neighbor tfacc-pg peer-group", "neighbor tfacc-pg remote-as 64510", "bgp listen range 192.0.2.0/24 peer-group tfacc-pg"),
				),
			},
			{ResourceName: pg, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccQuaggaBGPPeerGroupConfig(`
  enabled        = false
  name           = "tfacc-pg2"
  remote_as_mode = "internal"
  family         = ["ipv6"]
  default_route  = true
  update_source  = "lo0"
  prefix_list_out = opnsense_quagga_bgp_prefixlist.test.id
  route_map_in    = opnsense_quagga_bgp_routemap.test.id`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(pg, "enabled", "false"),
					resource.TestCheckResourceAttr(pg, "remote_as_mode", "internal"),
					resource.TestCheckResourceAttr(pg, "remote_as", "-1"),
					resource.TestCheckResourceAttr(pg, "family.#", "1"),
					resource.TestCheckTypeSetElemAttr(pg, "family.*", "ipv6"),
					resource.TestCheckResourceAttr(pg, "listen_ranges.#", "0"),
					resource.TestCheckResourceAttr(pg, "update_source", "lo0"),
					resource.TestCheckResourceAttr(pg, "prefix_list_in", ""),
					pairs,
				),
			},
		},
	})
}

// Only the required attribute, so null-vs-"" diffs show up as a non-empty
// plan after apply. BGP stays off.
func TestAccQuaggaBGPPeerGroupResource_Minimal(t *testing.T) {
	quaggaPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `resource "opnsense_quagga_bgp_peergroup" "test" {
  name = "tfacc-pg-min"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_peergroup.test", "family.#", "1"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_peergroup.test", "remote_as", "-1"),
				),
			},
			{ResourceName: "opnsense_quagga_bgp_peergroup.test", ImportState: true, ImportStateVerify: true},
		},
	})
}

func testAccQuaggaBGPPeerGroupConfig(body string) string {
	return testAccFRREnabledConfig("opnsense_quagga_bgp.test") + fmt.Sprintf(`
import {
  to = opnsense_quagga_bgp.test
  id = "quagga_bgp"
}

resource "opnsense_quagga_bgp" "test" {
  enabled = true
}

resource "opnsense_quagga_bgp_prefixlist" "test" {
  enabled     = false
  description = "tfacc-peergroup"
  name        = "tfacc-pg-prefixes"
  number      = 10
  action      = "permit"
  network     = "198.51.100.0/24"
}

resource "opnsense_quagga_bgp_routemap" "test" {
  enabled      = false
  description  = "tfacc-peergroup"
  name         = "tfacc-pg-routemap"
  action       = "permit"
  route_map_id = 30
}

resource "opnsense_quagga_bgp_peergroup" "test" {%s
}

data "opnsense_quagga_bgp_peergroup" "test" {
  id = opnsense_quagga_bgp_peergroup.test.id
}
`, body)
}
