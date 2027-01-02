package quagga_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const testAccOSPFPrefixList = `
resource "opnsense_quagga_ospf_prefixlist" "test" {
  enabled = false
  name    = "tfacc-ospf-pl"
  number  = 10
  network = "192.0.2.0/24"
}
`

func TestAccQuaggaOSPFAreaResource(t *testing.T) {
	quaggaFRR2PreCheck(t)

	const typ = "opnsense_quagga_ospf_area"
	attrs := []string{"enabled", "area_id", "type", "ranges.#", "prefix_list_in", "prefix_list_out"}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccOSPFPrefixList + `
resource "opnsense_quagga_ospf_area" "test" {
  enabled         = false
  area_id         = "0.0.0.1"
  type            = "stub no-summary"
  ranges          = ["198.51.100.0/24", "203.0.113.0/24"]
  prefix_list_in  = opnsense_quagga_ospf_prefixlist.test.id
  prefix_list_out = opnsense_quagga_ospf_prefixlist.test.id
}
` + ospfDataSource(typ),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "false"),
					resource.TestCheckResourceAttr(typ+".test", "area_id", "0.0.0.1"),
					resource.TestCheckResourceAttr(typ+".test", "type", "stub no-summary"),
					resource.TestCheckTypeSetElemAttr(typ+".test", "ranges.*", "203.0.113.0/24"),
					resource.TestCheckResourceAttrPair(typ+".test", "prefix_list_in", "opnsense_quagga_ospf_prefixlist.test", "id"),
					resource.TestCheckResourceAttrPair(typ+".test", "prefix_list_out", "opnsense_quagga_ospf_prefixlist.test", "id"),
					acctest.DataSourcePairs(typ, attrs...),
				),
			},
			{ResourceName: typ + ".test", ImportState: true, ImportStateVerify: true},
			{
				// Omitting every optional attribute clears the ranges and prefix lists.
				Config: testAccOSPFPrefixList + `
resource "opnsense_quagga_ospf_area" "test" {
  area_id = "0.0.0.2"
}
` + ospfDataSource(typ),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "true"),
					resource.TestCheckResourceAttr(typ+".test", "area_id", "0.0.0.2"),
					resource.TestCheckResourceAttr(typ+".test", "type", ""),
					resource.TestCheckResourceAttr(typ+".test", "ranges.#", "0"),
					resource.TestCheckResourceAttr(typ+".test", "prefix_list_in", ""),
					resource.TestCheckResourceAttr(typ+".test", "prefix_list_out", ""),
					acctest.DataSourcePairs(typ, attrs...),
				),
			},
		},
	})
}
