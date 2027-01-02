package quagga_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccQuaggaOSPFRouteMapResource(t *testing.T) {
	quaggaPreCheck(t)

	const typ = "opnsense_quagga_ospf_routemap"
	attrs := []string{"enabled", "name", "action", "route_map_id", "prefix_lists.#", "set"}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccOSPFPrefixList + `
resource "opnsense_quagga_ospf_routemap" "test" {
  enabled      = false
  name         = "tfacc-ospf-rm"
  action       = "deny"
  route_map_id = 10
  prefix_lists = [opnsense_quagga_ospf_prefixlist.test.id]
  set          = "metric 100"
}
` + ospfDataSource(typ),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "false"),
					resource.TestCheckResourceAttr(typ+".test", "name", "tfacc-ospf-rm"),
					resource.TestCheckResourceAttr(typ+".test", "action", "deny"),
					resource.TestCheckResourceAttr(typ+".test", "route_map_id", "10"),
					resource.TestCheckResourceAttrPair(typ+".test", "prefix_lists.0", "opnsense_quagga_ospf_prefixlist.test", "id"),
					resource.TestCheckResourceAttr(typ+".test", "set", "metric 100"),
					acctest.DataSourcePairs(typ, attrs...),
				),
			},
			{ResourceName: typ + ".test", ImportState: true, ImportStateVerify: true},
			{
				Config: testAccOSPFPrefixList + `
resource "opnsense_quagga_ospf_routemap" "test" {
  name         = "tfacc-ospf-rm2"
  route_map_id = 20
}
` + ospfDataSource(typ),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "true"),
					resource.TestCheckResourceAttr(typ+".test", "name", "tfacc-ospf-rm2"),
					resource.TestCheckResourceAttr(typ+".test", "action", "permit"),
					resource.TestCheckResourceAttr(typ+".test", "route_map_id", "20"),
					resource.TestCheckResourceAttr(typ+".test", "prefix_lists.#", "0"),
					resource.TestCheckResourceAttr(typ+".test", "set", ""),
					acctest.DataSourcePairs(typ, attrs...),
				),
			},
		},
	})
}
