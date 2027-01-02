package quagga_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const testAccOSPFRouteMap = `
resource "opnsense_quagga_ospf_routemap" "test" {
  enabled      = false
  name         = "tfacc-ospf-rm"
  route_map_id = 10
}
`

func TestAccQuaggaOSPFRedistributionResource(t *testing.T) {
	quaggaPreCheck(t)

	const typ = "opnsense_quagga_ospf_redistribution"
	attrs := []string{"enabled", "description", "redistribute", "route_map"}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccOSPFRouteMap + `
resource "opnsense_quagga_ospf_redistribution" "test" {
  enabled      = false
  description  = "tfacc-ospf-redistribution"
  redistribute = "static"
  route_map    = opnsense_quagga_ospf_routemap.test.id
}
` + ospfDataSource(typ),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "false"),
					resource.TestCheckResourceAttr(typ+".test", "description", "tfacc-ospf-redistribution"),
					resource.TestCheckResourceAttr(typ+".test", "redistribute", "static"),
					resource.TestCheckResourceAttrPair(typ+".test", "route_map", "opnsense_quagga_ospf_routemap.test", "id"),
					acctest.DataSourcePairs(typ, attrs...),
				),
			},
			{ResourceName: typ + ".test", ImportState: true, ImportStateVerify: true},
			{
				Config: testAccOSPFRouteMap + `
resource "opnsense_quagga_ospf_redistribution" "test" {
  redistribute = "connected"
}
` + ospfDataSource(typ),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "true"),
					resource.TestCheckResourceAttr(typ+".test", "description", ""),
					resource.TestCheckResourceAttr(typ+".test", "redistribute", "connected"),
					resource.TestCheckResourceAttr(typ+".test", "route_map", ""),
					acctest.DataSourcePairs(typ, attrs...),
				),
			},
		},
	})
}
