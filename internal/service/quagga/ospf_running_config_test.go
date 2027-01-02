package quagga_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccQuaggaOSPF_RunningConfig enables OSPF with one object of every type
// and checks what FRR loaded. The interface is passive on lo0 and the
// networks are documentation prefixes, so no adjacency can form. The last
// step puts the VM's settings back; CheckDestroy switches FRR and OSPF off
// even when a step fails.
func TestAccQuaggaOSPF_RunningConfig(t *testing.T) {
	quaggaFRR2PreCheck(t)
	restore := acctest.SnapshotSettings(t, "quagga/ospfsettings/get", "quagga/ospfsettings/set", "quagga/service/reconfigure")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableFRR("ospfsettings")),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_quagga_ospf" "test" {}`,
				ResourceName:       "opnsense_quagga_ospf.test",
				ImportState:        true,
				ImportStateId:      "quagga_ospf",
				ImportStatePersist: true,
			},
			{
				Config: testAccFRREnabledConfig("opnsense_quagga_ospf.test") + `
resource "opnsense_quagga_ospf" "test" {
  enabled   = true
  router_id = "192.0.2.1"
}

resource "opnsense_quagga_ospf_prefixlist" "test" {
  name    = "tfacc-ospf-pl"
  number  = 10
  network = "192.0.2.0/24"
}

resource "opnsense_quagga_ospf_routemap" "test" {
  name         = "tfacc-ospf-rm"
  route_map_id = 10
  prefix_lists = [opnsense_quagga_ospf_prefixlist.test.id]
}

resource "opnsense_quagga_ospf_redistribution" "test" {
  redistribute = "static"
  route_map    = opnsense_quagga_ospf_routemap.test.id
}

resource "opnsense_quagga_ospf_area" "test" {
  area_id        = "0.0.0.1"
  ranges         = ["198.51.100.0/24"]
  prefix_list_in = opnsense_quagga_ospf_prefixlist.test.id
}

resource "opnsense_quagga_ospf_network" "test" {
  ip_address = "192.0.2.0"
  area       = opnsense_quagga_ospf_area.test.id
}

# No area here: FRR refuses "ip ospf area" while network statements exist.
resource "opnsense_quagga_ospf_interface" "test" {
  interface = "lo0"
  passive   = true
  cost      = 10
}

resource "opnsense_quagga_ospf_neighbor" "test" {
  address       = "192.0.2.9"
  poll_interval = 30
}
`,
				Check: testAccCheckFRRRunningConfig(
					"ospf router-id 192.0.2.1",
					"redistribute static route-map tfacc-ospf-rm",
					"area 0.0.0.1 range 198.51.100.0/24",
					"area 0.0.0.1 filter-list prefix tfacc-ospf-pl in",
					"network 192.0.2.0/24 area 0.0.0.1",
					"ip ospf passive",
					"ip ospf cost 10",
					"neighbor 192.0.2.9 poll-interval 30",
					"ip prefix-list tfacc-ospf-pl seq 10 permit 192.0.2.0/24",
					"route-map tfacc-ospf-rm permit 10",
					"match ip address prefix-list tfacc-ospf-pl",
				),
			},
			{
				// Stop FRR, then put the VM's OSPF settings back.
				Config: testAccFRRDisabledConfig + `
resource "opnsense_quagga_ospf" "test" {
  enabled   = false
  router_id = ""
  ` + testAccFRRDisabledDependsOn + `
}
`,
				Check: resource.TestCheckResourceAttr("opnsense_quagga_ospf.test", "enabled", "false"),
			},
		},
	})
}
