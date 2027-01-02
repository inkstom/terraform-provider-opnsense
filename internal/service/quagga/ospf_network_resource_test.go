package quagga_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// testAccOSPFArea is a disabled area that networks and interfaces refer to.
const testAccOSPFArea = `
resource "opnsense_quagga_ospf_area" "test" {
  enabled = false
  area_id = "0.0.0.1"
}
`

func TestAccQuaggaOSPFNetworkResource(t *testing.T) {
	quaggaFRR2PreCheck(t)

	const typ = "opnsense_quagga_ospf_network"
	attrs := []string{"enabled", "ip_address", "netmask", "area"}
	config := func(body string) string {
		return testAccOSPFArea + fmt.Sprintf(`
resource "opnsense_quagga_ospf_network" "test" {
  area = opnsense_quagga_ospf_area.test.id
  %s
}
`, body) + ospfDataSource(typ)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(`enabled    = false
  ip_address = "192.0.2.0"
  netmask    = 28`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "false"),
					resource.TestCheckResourceAttr(typ+".test", "ip_address", "192.0.2.0"),
					resource.TestCheckResourceAttr(typ+".test", "netmask", "28"),
					resource.TestCheckResourceAttrPair(typ+".test", "area", "opnsense_quagga_ospf_area.test", "id"),
					acctest.DataSourcePairs(typ, attrs...),
				),
			},
			{ResourceName: typ + ".test", ImportState: true, ImportStateVerify: true},
			{
				Config: config(`ip_address = "198.51.100.0"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "true"),
					resource.TestCheckResourceAttr(typ+".test", "ip_address", "198.51.100.0"),
					resource.TestCheckResourceAttr(typ+".test", "netmask", "24"),
					acctest.DataSourcePairs(typ, attrs...),
				),
			},
		},
	})
}
