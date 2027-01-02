package quagga_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// ospfDataSource pairs a data source with the resource of the same type.
func ospfDataSource(typ string) string {
	return fmt.Sprintf(`
data %[1]q "test" {
  id = %[1]s.test.id
}
`, typ)
}

func TestAccQuaggaOSPFPrefixListResource(t *testing.T) {
	quaggaPreCheck(t)

	const typ = "opnsense_quagga_ospf_prefixlist"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "opnsense_quagga_ospf_prefixlist" "test" {
  enabled = false
  name    = "tfacc-ospf-pl"
  number  = 10
  action  = "deny"
  network = "192.0.2.0/24"
}
` + ospfDataSource(typ),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "false"),
					resource.TestCheckResourceAttr(typ+".test", "name", "tfacc-ospf-pl"),
					resource.TestCheckResourceAttr(typ+".test", "number", "10"),
					resource.TestCheckResourceAttr(typ+".test", "action", "deny"),
					resource.TestCheckResourceAttr(typ+".test", "network", "192.0.2.0/24"),
					acctest.DataSourcePairs(typ, "enabled", "name", "number", "action", "network"),
				),
			},
			{ResourceName: typ + ".test", ImportState: true, ImportStateVerify: true},
			{
				Config: `
resource "opnsense_quagga_ospf_prefixlist" "test" {
  name    = "tfacc-ospf-pl2"
  number  = 20
  network = "198.51.100.0/24"
}
` + ospfDataSource(typ),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "true"),
					resource.TestCheckResourceAttr(typ+".test", "name", "tfacc-ospf-pl2"),
					resource.TestCheckResourceAttr(typ+".test", "number", "20"),
					resource.TestCheckResourceAttr(typ+".test", "action", "permit"),
					acctest.DataSourcePairs(typ, "enabled", "name", "number", "action", "network"),
				),
			},
		},
	})
}
