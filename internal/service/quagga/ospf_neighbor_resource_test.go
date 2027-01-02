package quagga_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccQuaggaOSPFNeighborResource(t *testing.T) {
	quaggaPreCheck(t)

	const typ = "opnsense_quagga_ospf_neighbor"
	attrs := []string{"enabled", "description", "address", "poll_interval", "priority"}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "opnsense_quagga_ospf_neighbor" "test" {
  enabled       = false
  description   = "tfacc-ospf-neighbor"
  address       = "192.0.2.9"
  poll_interval = 30
  priority      = 5
}
` + ospfDataSource(typ),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "false"),
					resource.TestCheckResourceAttr(typ+".test", "description", "tfacc-ospf-neighbor"),
					resource.TestCheckResourceAttr(typ+".test", "address", "192.0.2.9"),
					resource.TestCheckResourceAttr(typ+".test", "poll_interval", "30"),
					resource.TestCheckResourceAttr(typ+".test", "priority", "5"),
					acctest.DataSourcePairs(typ, attrs...),
				),
			},
			{ResourceName: typ + ".test", ImportState: true, ImportStateVerify: true},
			{
				Config: `
resource "opnsense_quagga_ospf_neighbor" "test" {
  address = "192.0.2.10"
}
` + ospfDataSource(typ),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "true"),
					resource.TestCheckResourceAttr(typ+".test", "description", ""),
					resource.TestCheckResourceAttr(typ+".test", "address", "192.0.2.10"),
					resource.TestCheckResourceAttr(typ+".test", "poll_interval", "-1"),
					resource.TestCheckResourceAttr(typ+".test", "priority", "-1"),
					acctest.DataSourcePairs(typ, attrs...),
				),
			},
		},
	})
}
