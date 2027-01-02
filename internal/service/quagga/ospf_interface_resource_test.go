package quagga_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The tests put OSPF on lo0, which every box has and which carries no traffic.
func TestAccQuaggaOSPFInterfaceResource(t *testing.T) {
	quaggaFRR2PreCheck(t)

	const typ = "opnsense_quagga_ospf_interface"
	attrs := []string{"enabled", "interface", "passive", "auth_type", "auth_key", "auth_key_id", "area", "cost", "cost_demoted",
		"carp_depend_on", "hello_interval", "dead_interval", "retransmit_interval", "transmit_delay", "priority", "bfd", "network_type", "p2mp_options"}
	config := func(body string) string {
		return testAccOSPFArea + fmt.Sprintf(`
resource "opnsense_quagga_ospf_interface" "test" {
  interface = "lo0"
  %s
}
`, body) + ospfDataSource(typ)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(`enabled             = false
  passive             = true
  auth_type           = "message-digest"
  auth_key            = "tfacc-key"
  auth_key_id         = 5
  area                = opnsense_quagga_ospf_area.test.id
  cost                = 10
  cost_demoted        = 100
  hello_interval      = 5
  dead_interval       = 20
  retransmit_interval = 6
  transmit_delay      = 2
  priority            = 3
  bfd                 = true
  network_type        = "point-to-multipoint"
  p2mp_options        = "delay-reflood"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "false"),
					resource.TestCheckResourceAttr(typ+".test", "interface", "lo0"),
					resource.TestCheckResourceAttr(typ+".test", "passive", "true"),
					resource.TestCheckResourceAttr(typ+".test", "auth_type", "message-digest"),
					resource.TestCheckResourceAttr(typ+".test", "auth_key", "tfacc-key"),
					resource.TestCheckResourceAttr(typ+".test", "auth_key_id", "5"),
					resource.TestCheckResourceAttrPair(typ+".test", "area", "opnsense_quagga_ospf_area.test", "id"),
					resource.TestCheckResourceAttr(typ+".test", "cost", "10"),
					resource.TestCheckResourceAttr(typ+".test", "cost_demoted", "100"),
					resource.TestCheckResourceAttr(typ+".test", "hello_interval", "5"),
					resource.TestCheckResourceAttr(typ+".test", "dead_interval", "20"),
					resource.TestCheckResourceAttr(typ+".test", "retransmit_interval", "6"),
					resource.TestCheckResourceAttr(typ+".test", "transmit_delay", "2"),
					resource.TestCheckResourceAttr(typ+".test", "priority", "3"),
					resource.TestCheckResourceAttr(typ+".test", "bfd", "true"),
					resource.TestCheckResourceAttr(typ+".test", "network_type", "point-to-multipoint"),
					resource.TestCheckResourceAttr(typ+".test", "p2mp_options", "delay-reflood"),
					acctest.DataSourcePairs(typ, attrs...),
				),
			},
			{ResourceName: typ + ".test", ImportState: true, ImportStateVerify: true},
			{
				Config: config(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "true"),
					resource.TestCheckResourceAttr(typ+".test", "passive", "false"),
					resource.TestCheckResourceAttr(typ+".test", "auth_type", ""),
					resource.TestCheckResourceAttr(typ+".test", "auth_key", ""),
					resource.TestCheckResourceAttr(typ+".test", "auth_key_id", "1"),
					resource.TestCheckResourceAttr(typ+".test", "area", ""),
					resource.TestCheckResourceAttr(typ+".test", "cost", "-1"),
					resource.TestCheckResourceAttr(typ+".test", "hello_interval", "-1"),
					resource.TestCheckResourceAttr(typ+".test", "bfd", "false"),
					resource.TestCheckResourceAttr(typ+".test", "network_type", ""),
					resource.TestCheckResourceAttr(typ+".test", "p2mp_options", ""),
					acctest.DataSourcePairs(typ, attrs...),
				),
			},
		},
	})
}
