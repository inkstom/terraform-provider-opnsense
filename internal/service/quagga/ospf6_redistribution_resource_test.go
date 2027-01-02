package quagga_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccQuaggaOSPF6RedistributionResource(t *testing.T) {
	quaggaPreCheck(t)

	const res = "opnsense_quagga_ospf6_redistribution.test"
	pairs := acctest.DataSourcePairs("opnsense_quagga_ospf6_redistribution", "description", "enabled", "redistribute", "route_map")
	// No attributes at all: every one has a default.
	minimal := testAccQuaggaOSPF6RedistributionConfig(``)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: minimal,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "enabled", "true"),
					resource.TestCheckResourceAttr(res, "description", ""),
					resource.TestCheckResourceAttr(res, "redistribute", "connected"),
					resource.TestCheckResourceAttr(res, "route_map", ""),
					pairs,
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccQuaggaOSPF6RedistributionConfig(`enabled      = false
  description  = "tfacc-ospf6-redistribution"
  redistribute = "static"
  route_map    = opnsense_quagga_ospf6_routemap.test.id`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "enabled", "false"),
					resource.TestCheckResourceAttr(res, "description", "tfacc-ospf6-redistribution"),
					resource.TestCheckResourceAttr(res, "redistribute", "static"),
					resource.TestCheckResourceAttrPair(res, "route_map", "opnsense_quagga_ospf6_routemap.test", "id"),
					pairs,
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: minimal,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "route_map", ""),
					resource.TestCheckResourceAttr(res, "redistribute", "connected"),
					pairs,
				),
			},
		},
	})
}

func testAccQuaggaOSPF6RedistributionConfig(body string) string {
	return `
resource "opnsense_quagga_ospf6_routemap" "test" {
  name         = "tfacc-ospf6-redistribution"
  route_map_id = 10
}

resource "opnsense_quagga_ospf6_redistribution" "test" {
  ` + body + `
}

data "opnsense_quagga_ospf6_redistribution" "test" {
  id = opnsense_quagga_ospf6_redistribution.test.id
}
`
}
