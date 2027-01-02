package quagga_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccQuaggaOSPF6RouteMapResource(t *testing.T) {
	quaggaPreCheck(t)

	const res = "opnsense_quagga_ospf6_routemap.test"
	pairs := acctest.DataSourcePairs("opnsense_quagga_ospf6_routemap", "action", "enabled", "name", "prefix_lists.#", "route_map_id", "set")
	minimal := testAccQuaggaOSPF6RouteMapConfig(`name         = "tfacc-ospf6-rm"
  route_map_id = 10`)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: minimal,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "name", "tfacc-ospf6-rm"),
					resource.TestCheckResourceAttr(res, "route_map_id", "10"),
					resource.TestCheckResourceAttr(res, "enabled", "true"),
					resource.TestCheckResourceAttr(res, "action", "permit"),
					resource.TestCheckResourceAttr(res, "prefix_lists.#", "0"),
					resource.TestCheckResourceAttr(res, "set", ""),
					pairs,
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccQuaggaOSPF6RouteMapConfig(`enabled      = false
  name         = "tfacc-ospf6-rm2"
  action       = "deny"
  route_map_id = 99
  prefix_lists = [opnsense_quagga_ospf6_prefixlist.a.id, opnsense_quagga_ospf6_prefixlist.b.id]
  set          = "metric 100"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "enabled", "false"),
					resource.TestCheckResourceAttr(res, "name", "tfacc-ospf6-rm2"),
					resource.TestCheckResourceAttr(res, "action", "deny"),
					resource.TestCheckResourceAttr(res, "route_map_id", "99"),
					resource.TestCheckResourceAttr(res, "prefix_lists.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(res, "prefix_lists.*", "opnsense_quagga_ospf6_prefixlist.b", "id"),
					resource.TestCheckResourceAttr(res, "set", "metric 100"),
					pairs,
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: minimal,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "prefix_lists.#", "0"),
					resource.TestCheckResourceAttr(res, "set", ""),
					pairs,
				),
			},
		},
	})
}

// Two differently named prefix lists: entries sharing a name collapse into
// one reference (see the prefix_lists description).
func testAccQuaggaOSPF6RouteMapConfig(body string) string {
	return `
resource "opnsense_quagga_ospf6_prefixlist" "a" {
  name    = "tfacc-ospf6-rm-a"
  number  = 10
  network = "2001:db8:a::/48"
}

resource "opnsense_quagga_ospf6_prefixlist" "b" {
  name    = "tfacc-ospf6-rm-b"
  number  = 10
  network = "2001:db8:b::/48"
}

resource "opnsense_quagga_ospf6_routemap" "test" {
  ` + body + `
}

data "opnsense_quagga_ospf6_routemap" "test" {
  id = opnsense_quagga_ospf6_routemap.test.id
}
`
}
