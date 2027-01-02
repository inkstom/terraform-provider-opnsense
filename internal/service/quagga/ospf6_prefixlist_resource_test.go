package quagga_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccQuaggaOSPF6PrefixListResource(t *testing.T) {
	quaggaPreCheck(t)

	const res = "opnsense_quagga_ospf6_prefixlist.test"
	pairs := acctest.DataSourcePairs("opnsense_quagga_ospf6_prefixlist", "action", "enabled", "name", "network", "number")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Only the required attributes, so defaults read back as planned.
				Config: testAccQuaggaOSPF6PrefixListConfig(`name    = "tfacc-ospf6-pl"
  number  = 10
  network = "2001:db8::/32"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "name", "tfacc-ospf6-pl"),
					resource.TestCheckResourceAttr(res, "number", "10"),
					resource.TestCheckResourceAttr(res, "network", "2001:db8::/32"),
					resource.TestCheckResourceAttr(res, "enabled", "true"),
					resource.TestCheckResourceAttr(res, "action", "permit"),
					pairs,
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccQuaggaOSPF6PrefixListConfig(`enabled = false
  name    = "tfacc-ospf6-pl2"
  number  = 99
  action  = "deny"
  network = "2001:db8:1::/48 le 64"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "enabled", "false"),
					resource.TestCheckResourceAttr(res, "name", "tfacc-ospf6-pl2"),
					resource.TestCheckResourceAttr(res, "number", "99"),
					resource.TestCheckResourceAttr(res, "action", "deny"),
					resource.TestCheckResourceAttr(res, "network", "2001:db8:1::/48 le 64"),
					pairs,
				),
			},
			{ResourceName: res, ImportState: true, ImportStateVerify: true},
		},
	})
}

func testAccQuaggaOSPF6PrefixListConfig(body string) string {
	return fmt.Sprintf(`
resource "opnsense_quagga_ospf6_prefixlist" "test" {
  %s
}

data "opnsense_quagga_ospf6_prefixlist" "test" {
  id = opnsense_quagga_ospf6_prefixlist.test.id
}
`, body)
}
