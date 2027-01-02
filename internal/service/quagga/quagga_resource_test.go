package quagga_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// quaggaPreCheck skips without TF_ACC and without the os-frr plugin.
func quaggaPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-frr", "/api/quagga/bgp/get")
}

// quaggaFRR2PreCheck skips on os-frr 1.x (OPNsense 26.1), where OSPF networks
// and interfaces name an area by its ID, areas have no ranges or prefix lists
// and OSPFv3 has no areas. Only os-frr 2.0 serves ospf6settings/get_area.
func quaggaFRR2PreCheck(t *testing.T) {
	t.Helper()
	quaggaPreCheck(t)
	acctest.PluginPreCheck(t, "os-frr 2.0", "/api/quagga/ospf6settings/get_area")
}

// testAccQuaggaConfig builds a route map that references an AS path, prefix
// list and community list, and a neighbor that uses the prefix list and
// route map. The objects stay disabled so FRR never opens a session.
func testAccQuaggaConfig(desc string, localPref int, md5 string) string {
	return fmt.Sprintf(`
resource "opnsense_quagga_bgp_aspath" "test" {
  enabled     = false
  description = "tf-acc-%[1]s"
  number      = 64500
  action      = "permit"
  as          = "_64501$"
}

resource "opnsense_quagga_bgp_prefixlist" "test" {
  enabled     = false
  description = "tf-acc-%[1]s"
  name        = "tf-acc-prefixes"
  number      = 10
  action      = "permit"
  network     = "198.51.100.0/24"
}

resource "opnsense_quagga_bgp_communitylist" "test" {
  enabled     = false
  description = "tf-acc-%[1]s"
  number      = 100
  seq_number  = 10
  action      = "deny"
  community   = "64500:666"
}

resource "opnsense_quagga_bgp_routemap" "test" {
  enabled         = false
  description     = "tf-acc-%[1]s"
  name            = "tf-acc-routemap"
  action          = "permit"
  route_map_id    = 10
  aspaths         = [opnsense_quagga_bgp_aspath.test.id]
  prefix_lists    = [opnsense_quagga_bgp_prefixlist.test.id]
  community_lists = [opnsense_quagga_bgp_communitylist.test.id]
  set             = "local-preference %[2]d"
}

resource "opnsense_quagga_bgp_neighbor" "test" {
  enabled         = false
  description     = "tf-acc-%[1]s"
  peer_ip         = "192.0.2.1"
  remote_as       = 64501
  md5_password    = %[3]q
  local_ip        = "192.0.2.2" # OPNsense requires it with a password
  keep_alive      = 30
  hold_down       = 90
  prefix_list_in  = opnsense_quagga_bgp_prefixlist.test.id
  route_map_out   = opnsense_quagga_bgp_routemap.test.id
}

data "opnsense_quagga_bgp_aspath" "test" {
  id = opnsense_quagga_bgp_aspath.test.id
}

data "opnsense_quagga_bgp_prefixlist" "test" {
  id = opnsense_quagga_bgp_prefixlist.test.id
}

data "opnsense_quagga_bgp_communitylist" "test" {
  id = opnsense_quagga_bgp_communitylist.test.id
}

data "opnsense_quagga_bgp_routemap" "test" {
  id = opnsense_quagga_bgp_routemap.test.id
}

data "opnsense_quagga_bgp_neighbor" "test" {
  id = opnsense_quagga_bgp_neighbor.test.id
}
`, desc, localPref, md5)
}

func TestAccQuaggaBGPResources(t *testing.T) {
	quaggaPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccQuaggaConfig("first", 200, "tf-acc-secret"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_aspath.test", "as", "_64501$"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_prefixlist.test", "network", "198.51.100.0/24"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_prefixlist.test", "ip_version", "IPv4"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_communitylist.test", "community", "64500:666"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_routemap.test", "set", "local-preference 200"),
					resource.TestCheckResourceAttrPair("opnsense_quagga_bgp_routemap.test", "aspaths.0", "opnsense_quagga_bgp_aspath.test", "id"),
					resource.TestCheckResourceAttrPair("opnsense_quagga_bgp_neighbor.test", "prefix_list_in", "opnsense_quagga_bgp_prefixlist.test", "id"),
					resource.TestCheckResourceAttrPair("opnsense_quagga_bgp_neighbor.test", "route_map_out", "opnsense_quagga_bgp_routemap.test", "id"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_neighbor.test", "hold_down", "90"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_neighbor.test", "weight", "-1"),
					resource.TestCheckResourceAttrPair("data.opnsense_quagga_bgp_aspath.test", "as", "opnsense_quagga_bgp_aspath.test", "as"),
					resource.TestCheckResourceAttrPair("data.opnsense_quagga_bgp_prefixlist.test", "name", "opnsense_quagga_bgp_prefixlist.test", "name"),
					resource.TestCheckResourceAttrPair("data.opnsense_quagga_bgp_communitylist.test", "community", "opnsense_quagga_bgp_communitylist.test", "community"),
					resource.TestCheckResourceAttrPair("data.opnsense_quagga_bgp_routemap.test", "set", "opnsense_quagga_bgp_routemap.test", "set"),
					resource.TestCheckResourceAttrPair("data.opnsense_quagga_bgp_neighbor.test", "peer_ip", "opnsense_quagga_bgp_neighbor.test", "peer_ip"),
					acctest.DataSourcePairs("opnsense_quagga_bgp_aspath", "action", "as", "description", "enabled", "number"),
					acctest.DataSourcePairs("opnsense_quagga_bgp_prefixlist", "action", "description", "enabled", "ip_version", "name", "network", "number"),
					acctest.DataSourcePairs("opnsense_quagga_bgp_communitylist", "action", "community", "description", "enabled", "number", "seq_number"),
					acctest.DataSourcePairs("opnsense_quagga_bgp_routemap", "action", "aspaths.#", "community_lists.#", "description", "enabled", "name", "prefix_lists.#", "route_map_id", "set"),
					acctest.DataSourcePairs("opnsense_quagga_bgp_neighbor", "enabled", "description", "peer_ip", "remote_as", "weight", "local_ip", "update_source", "link_local_interface",
						"next_hop_self", "next_hop_self_all", "multi_hop", "multi_protocol", "rr_client", "bfd", "keep_alive", "hold_down", "connect_timer",
						"default_route", "as_override", "disable_connected_check", "attribute_unchanged", "prefix_list_in", "prefix_list_out", "route_map_in", "route_map_out"),
				),
			},
			{ResourceName: "opnsense_quagga_bgp_aspath.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_quagga_bgp_prefixlist.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_quagga_bgp_communitylist.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_quagga_bgp_routemap.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_quagga_bgp_neighbor.test", ImportState: true, ImportStateVerify: true},
			{
				Config: testAccQuaggaConfig("second", 300, "tf-acc-secret-2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_aspath.test", "description", "tf-acc-second"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_routemap.test", "set", "local-preference 300"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_neighbor.test", "md5_password", "tf-acc-secret-2"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_neighbor.test", "description", "tf-acc-second"),
					acctest.DataSourcePairs("opnsense_quagga_bgp_aspath"),
					acctest.DataSourcePairs("opnsense_quagga_bgp_prefixlist"),
					acctest.DataSourcePairs("opnsense_quagga_bgp_communitylist"),
					acctest.DataSourcePairs("opnsense_quagga_bgp_routemap"),
					acctest.DataSourcePairs("opnsense_quagga_bgp_neighbor"),
				),
			},
		},
	})
}

// Every BGP object with only its required attributes, so null-vs-"" diffs
// show up as a non-empty plan after apply. The objects default to enabled and
// BGP runs (with the VM's AS number), so FRR's running config shows each one;
// CheckDestroy switches BGP and FRR off again.
func TestAccQuaggaBGPResources_Minimal(t *testing.T) {
	quaggaPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccDisableFRR("bgp"),
		Steps: []resource.TestStep{
			{
				Config: testAccFRREnabledConfig("opnsense_quagga_bgp.test") + `
import {
  to = opnsense_quagga_bgp.test
  id = "quagga_bgp"
}

resource "opnsense_quagga_bgp" "test" {
  enabled = true
}

resource "opnsense_quagga_bgp_aspath" "test" {
  number = 64500
  as     = "_64501$"
}

resource "opnsense_quagga_bgp_prefixlist" "test" {
  name    = "tfacc-min"
  number  = 10
  network = "198.51.100.0/24"
}

resource "opnsense_quagga_bgp_communitylist" "test" {
  number     = 100
  seq_number = 10
  community  = "64500:100"
}

resource "opnsense_quagga_bgp_routemap" "test" {
  name         = "tfacc-min"
  route_map_id = 10
}

resource "opnsense_quagga_bgp_neighbor" "test" {
  peer_ip   = "192.0.2.1"
  remote_as = 64501
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_aspath.test", "action", "permit"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_prefixlist.test", "ip_version", "IPv4"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_communitylist.test", "description", ""),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_routemap.test", "aspaths.#", "0"),
					resource.TestCheckResourceAttr("opnsense_quagga_bgp_neighbor.test", "md5_password", ""),
					testAccCheckFRRRunningConfig(
						"bgp as-path access-list 64500", "_64501$",
						"ip prefix-list tfacc-min seq 10 permit 198.51.100.0/24",
						"bgp community-list 100", "64500:100",
						"route-map tfacc-min permit 10",
						"neighbor 192.0.2.1 remote-as 64501",
					),
				),
			},
			{ResourceName: "opnsense_quagga_bgp_aspath.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_quagga_bgp_prefixlist.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_quagga_bgp_communitylist.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_quagga_bgp_routemap.test", ImportState: true, ImportStateVerify: true},
			{ResourceName: "opnsense_quagga_bgp_neighbor.test", ImportState: true, ImportStateVerify: true},
		},
	})
}

func TestAccQuaggaDataSources_NotFound(t *testing.T) {
	quaggaPreCheck(t)

	// Types whose os-frr 1.x model differs; see quaggaFRR2PreCheck.
	frr2 := map[string]bool{"opnsense_quagga_ospf_area": true, "opnsense_quagga_ospf_network": true, "opnsense_quagga_ospf_interface": true, "opnsense_quagga_ospf6_area": true, "opnsense_quagga_ospf6_interface": true}
	for _, typ := range []string{
		"opnsense_quagga_bgp_aspath", "opnsense_quagga_bgp_prefixlist", "opnsense_quagga_bgp_communitylist",
		"opnsense_quagga_bgp_routemap", "opnsense_quagga_bgp_neighbor", "opnsense_quagga_bgp_redistribution",
		"opnsense_quagga_bfd_neighbor", "opnsense_quagga_bgp_peergroup", "opnsense_quagga_static_route",
		"opnsense_quagga_ospf_prefixlist",
		"opnsense_quagga_ospf_area",
		"opnsense_quagga_ospf_network",
		"opnsense_quagga_ospf_neighbor",
		"opnsense_quagga_ospf_interface",
		"opnsense_quagga_ospf_routemap",
		"opnsense_quagga_ospf_redistribution",
		"opnsense_quagga_ospf6_prefixlist",
		"opnsense_quagga_ospf6_area",
		"opnsense_quagga_ospf6_routemap",
		"opnsense_quagga_ospf6_redistribution",
		"opnsense_quagga_ospf6_interface",
	} {
		t.Run(typ, func(t *testing.T) {
			if frr2[typ] {
				quaggaFRR2PreCheck(t)
			}
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config:      `data "` + typ + `" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
						ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
					},
				},
			})
		})
	}
}
