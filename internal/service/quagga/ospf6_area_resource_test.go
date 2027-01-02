package quagga_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccQuaggaOSPF6AreaResource(t *testing.T) {
	quaggaFRR2PreCheck(t)

	const res = "opnsense_quagga_ospf6_area.test"
	pairs := acctest.DataSourcePairs("opnsense_quagga_ospf6_area", "area_id", "enabled", "prefix_list_in", "prefix_list_out", "ranges.#", "type")
	minimal := testAccQuaggaOSPF6AreaConfig(`area_id = "0.0.0.1"`)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: minimal,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "area_id", "0.0.0.1"),
					resource.TestCheckResourceAttr(res, "enabled", "true"),
					resource.TestCheckResourceAttr(res, "type", "normal"),
					resource.TestCheckResourceAttr(res, "ranges.#", "0"),
					resource.TestCheckResourceAttr(res, "prefix_list_in", ""),
					resource.TestCheckResourceAttr(res, "prefix_list_out", ""),
					pairs,
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccQuaggaOSPF6AreaConfig(`enabled         = false
  area_id         = "0.0.0.2"
  type            = "nssa no-summary"
  ranges          = ["2001:db8:1::/48", "2001:db8:2::/48"]
  prefix_list_in  = opnsense_quagga_ospf6_prefixlist.test.id
  prefix_list_out = opnsense_quagga_ospf6_prefixlist.test.id`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "enabled", "false"),
					resource.TestCheckResourceAttr(res, "area_id", "0.0.0.2"),
					resource.TestCheckResourceAttr(res, "type", "nssa no-summary"),
					resource.TestCheckResourceAttr(res, "ranges.#", "2"),
					resource.TestCheckTypeSetElemAttr(res, "ranges.*", "2001:db8:2::/48"),
					resource.TestCheckResourceAttrPair(res, "prefix_list_in", "opnsense_quagga_ospf6_prefixlist.test", "id"),
					resource.TestCheckResourceAttrPair(res, "prefix_list_out", "opnsense_quagga_ospf6_prefixlist.test", "id"),
					pairs,
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			// Back to the defaults: the prefix lists and ranges must clear.
			{
				Config: minimal,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "type", "normal"),
					resource.TestCheckResourceAttr(res, "ranges.#", "0"),
					resource.TestCheckResourceAttr(res, "prefix_list_in", ""),
					resource.TestCheckResourceAttr(res, "prefix_list_out", ""),
					pairs,
				),
			},
		},
	})
}

func testAccQuaggaOSPF6AreaConfig(body string) string {
	return `
resource "opnsense_quagga_ospf6_prefixlist" "test" {
  name    = "tfacc-ospf6-area"
  number  = 10
  network = "2001:db8::/32"
}

resource "opnsense_quagga_ospf6_area" "test" {
  ` + body + `
}

data "opnsense_quagga_ospf6_area" "test" {
  id = opnsense_quagga_ospf6_area.test.id
}
`
}
