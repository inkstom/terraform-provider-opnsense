package quagga_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccQuaggaOSPF6InterfaceResource(t *testing.T) {
	quaggaFRR2PreCheck(t)

	const res = "opnsense_quagga_ospf6_interface.test"
	pairs := acctest.DataSourcePairs("opnsense_quagga_ospf6_interface", "area", "bfd", "carp_depend_on", "cost", "cost_demoted", "dead_interval",
		"enabled", "hello_interval", "interface", "network_type", "passive", "priority", "retransmit_interval", "transmit_delay")
	minimal := testAccQuaggaOSPF6InterfaceConfig(`interface = "lo0"
  area      = opnsense_quagga_ospf6_area.a.id`)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: minimal,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "interface", "lo0"),
					resource.TestCheckResourceAttrPair(res, "area", "opnsense_quagga_ospf6_area.a", "id"),
					resource.TestCheckResourceAttr(res, "enabled", "true"),
					resource.TestCheckResourceAttr(res, "passive", "false"),
					resource.TestCheckResourceAttr(res, "cost", "-1"),
					resource.TestCheckResourceAttr(res, "priority", "-1"),
					resource.TestCheckResourceAttr(res, "carp_depend_on", ""),
					resource.TestCheckResourceAttr(res, "bfd", "false"),
					resource.TestCheckResourceAttr(res, "network_type", ""),
					pairs,
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccQuaggaOSPF6InterfaceConfig(`enabled             = false
  interface           = "lo0"
  area                = opnsense_quagga_ospf6_area.b.id
  passive             = true
  cost                = 100
  cost_demoted        = 65535
  hello_interval      = 5
  dead_interval       = 20
  retransmit_interval = 7
  transmit_delay      = 2
  priority            = 0
  bfd                 = true
  network_type        = "point-to-point"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "enabled", "false"),
					resource.TestCheckResourceAttrPair(res, "area", "opnsense_quagga_ospf6_area.b", "id"),
					resource.TestCheckResourceAttr(res, "passive", "true"),
					resource.TestCheckResourceAttr(res, "cost", "100"),
					resource.TestCheckResourceAttr(res, "cost_demoted", "65535"),
					resource.TestCheckResourceAttr(res, "hello_interval", "5"),
					resource.TestCheckResourceAttr(res, "dead_interval", "20"),
					resource.TestCheckResourceAttr(res, "retransmit_interval", "7"),
					resource.TestCheckResourceAttr(res, "transmit_delay", "2"),
					resource.TestCheckResourceAttr(res, "priority", "0"),
					resource.TestCheckResourceAttr(res, "bfd", "true"),
					resource.TestCheckResourceAttr(res, "network_type", "point-to-point"),
					pairs,
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: minimal,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "cost", "-1"),
					resource.TestCheckResourceAttr(res, "priority", "-1"),
					resource.TestCheckResourceAttr(res, "network_type", ""),
					pairs,
				),
			},
		},
	})
}

func testAccQuaggaOSPF6InterfaceConfig(body string) string {
	return `
resource "opnsense_quagga_ospf6_area" "a" {
  area_id = "0.0.0.1"
}

resource "opnsense_quagga_ospf6_area" "b" {
  area_id = "0.0.0.2"
}

resource "opnsense_quagga_ospf6_interface" "test" {
  ` + body + `
}

data "opnsense_quagga_ospf6_interface" "test" {
  id = opnsense_quagga_ospf6_interface.test.id
}
`
}

// TestAccQuaggaOSPF6RunningConfig switches FRR and ospf6d on and checks that
// every OSPFv3 object reaches FRR's running configuration. OSPF runs passive
// on lo0 only, so it never forms an adjacency. The last step puts the VM's
// settings back; CheckDestroy switches FRR and OSPFv3 off even when a step
// fails.
func TestAccQuaggaOSPF6RunningConfig(t *testing.T) {
	quaggaFRR2PreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccDisableFRR("ospf6settings"),
		Steps: []resource.TestStep{
			{
				Config: testAccFRREnabledConfig("opnsense_quagga_ospf6.test") + `
import {
  to = opnsense_quagga_ospf6.test
  id = "quagga_ospf6"
}

resource "opnsense_quagga_ospf6" "test" {
  enabled          = true
  router_id        = "192.0.2.1"
  originate        = true
  originate_metric = 20
}

resource "opnsense_quagga_ospf6_prefixlist" "test" {
  name    = "tfacc-ospf6-live"
  number  = 10
  network = "2001:db8::/32"
}

resource "opnsense_quagga_ospf6_area" "test" {
  area_id        = "0.0.0.1"
  type           = "nssa"
  ranges         = ["2001:db8:1::/48"]
  prefix_list_in = opnsense_quagga_ospf6_prefixlist.test.id
}

resource "opnsense_quagga_ospf6_routemap" "test" {
  name         = "tfacc-ospf6-live"
  route_map_id = 10
  prefix_lists = [opnsense_quagga_ospf6_prefixlist.test.id]
  set          = "metric 100"
}

resource "opnsense_quagga_ospf6_redistribution" "test" {
  redistribute = "static"
  route_map    = opnsense_quagga_ospf6_routemap.test.id
}

resource "opnsense_quagga_ospf6_interface" "test" {
  interface = "lo0"
  area      = opnsense_quagga_ospf6_area.test.id
  passive   = true
  cost      = 10
}
`,
				Check: testAccCheckFRRRunningConfig(
					"ipv6 prefix-list tfacc-ospf6-live seq 10 permit 2001:db8::/32",
					"route-map tfacc-ospf6-live permit 10\n match ipv6 address prefix-list tfacc-ospf6-live\n set metric 100",
					"interface lo0\n ipv6 ospf6 area 0.0.0.1\n ipv6 ospf6 cost 10\n ipv6 ospf6 passive",
					"router ospf6\n ospf6 router-id 192.0.2.1",
					" redistribute static route-map tfacc-ospf6-live",
					" area 0.0.0.1 range 2001:db8:1::/48",
					" area 0.0.0.1 nssa\n",
					" area 0.0.0.1 filter-list prefix tfacc-ospf6-live in",
					" default-information originate metric 20",
				),
			},
			{
				// Stop FRR, then put the VM's OSPFv3 settings back.
				Config: testAccFRRDisabledConfig + `
resource "opnsense_quagga_ospf6" "test" {
  enabled          = false
  router_id        = ""
  originate        = false
  originate_metric = -1
  ` + testAccFRRDisabledDependsOn + `
}
`,
				Check: resource.TestCheckResourceAttr("opnsense_quagga_ospf6.test", "enabled", "false"),
			},
		},
	})
}
