package interfaces_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccInterfacesVipProxyArpResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccVipResourceConfig("proxyarp", "Proxy ARP VIP test", "wan", "192.168.2.22/32", false, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "mode", "proxyarp"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "description", "Proxy ARP VIP test"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "network", "192.168.2.22/32"),
					resource.TestCheckResourceAttrSet("opnsense_interfaces_vip.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_interfaces_vip.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccVipResourceConfig("proxyarp", "Updated Proxy ARP VIP", "wan", "192.168.2.23/32", false, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "mode", "proxyarp"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "description", "Updated Proxy ARP VIP"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "network", "192.168.2.23/32"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccInterfacesVipIpAliasResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccVipResourceConfig("ipalias", "IP Alias VIP test", "wan", "192.168.2.24/32", false, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "mode", "ipalias"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "description", "IP Alias VIP test"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "network", "192.168.2.24/32"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "no_bind", "false"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "no_expand", "false"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "no_sync", "false"),
					resource.TestCheckResourceAttrSet("opnsense_interfaces_vip.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_interfaces_vip.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccVipResourceConfig("ipalias", "Updated IP Alias VIP", "wan", "192.168.2.25/32", true, "no_expand = true\n  no_sync   = true"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "mode", "ipalias"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "description", "Updated IP Alias VIP"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "network", "192.168.2.25/32"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "no_bind", "true"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "no_expand", "true"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "no_sync", "true"),
				),
			},
			{
				ResourceName:      "opnsense_interfaces_vip.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Clear them again.
			{
				Config: testAccVipResourceConfig("ipalias", "Updated IP Alias VIP", "wan", "192.168.2.25/32", true, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "no_expand", "false"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "no_sync", "false"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccVipResourceConfig(mode, description, interf, network string, noBind bool, extra string) string {
	return fmt.Sprintf(`
resource "opnsense_interfaces_vip" "test" {
  mode         = %[1]q
  description  = %[2]q
  interface    = %[3]q
  network      = %[4]q
  no_bind      = %[5]t
  %[6]s
}
`, mode, description, interf, network, noBind, extra)
}

func TestAccInterfacesVipCarpResource(t *testing.T) {
	const addr = "192.0.2.41"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			return testAccCheckVipCarp(addr, "", "", "", "")
		},
		Steps: []resource.TestStep{
			{
				Config: testAccVipCarpResourceConfig(addr, "tf-acc-carp-pw", 2, 100, "192.0.2.50"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "mode", "carp"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "vhid", "213"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "advbase", "2"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "advskew", "100"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "password", "tf-acc-carp-pw"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "peer", "192.0.2.50"),
					resource.TestCheckNoResourceAttr("opnsense_interfaces_vip.test", "peer6"),
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_vip.test", "peer", "opnsense_interfaces_vip.test", "peer"),
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_vip.test", "password", "opnsense_interfaces_vip.test", "password"),
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_vip.test", "vhid", "opnsense_interfaces_vip.test", "vhid"),
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_vip.test", "advbase", "opnsense_interfaces_vip.test", "advbase"),
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_vip.test", "advskew", "opnsense_interfaces_vip.test", "advskew"),
					func(*terraform.State) error { return testAccCheckVipCarp(addr, "213", "2", "100", "192.0.2.50") },
				),
			},
			{
				ResourceName:      "opnsense_interfaces_vip.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccVipCarpResourceConfig(addr, "tf-acc-carp-pw2", 1, 50, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "advbase", "1"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vip.test", "advskew", "50"),
					resource.TestCheckResourceAttr("data.opnsense_interfaces_vip.test", "password", "tf-acc-carp-pw2"),
					resource.TestCheckNoResourceAttr("opnsense_interfaces_vip.test", "peer"),
					// Removing peer from config must put CARP back on multicast.
					func(*terraform.State) error { return testAccCheckVipCarp(addr, "213", "1", "50", "224.0.0.18") },
				),
			},
		},
	})
}

// testAccCheckVipCarp reads the live CARP settings of addr on wan from the interface overview.
// An empty vhid means the address must be gone.
func testAccCheckVipCarp(addr, vhid, advbase, advskew, peer string) error {
	c := &interfaces.Controller{Api: api.NewClient(api.Options{
		Uri:           os.Getenv("OPNSENSE_URI"),
		APIKey:        os.Getenv("OPNSENSE_API_KEY"),
		APISecret:     os.Getenv("OPNSENSE_API_SECRET"),
		AllowInsecure: true,
		MaxRetries:    4,
		MinBackoff:    1,
		MaxBackoff:    30,
	})}
	info, err := c.OverviewGet(context.Background())
	if err != nil {
		return err
	}
	for _, row := range info.Rows {
		for _, ip := range row.IPv4 {
			if !strings.HasPrefix(ip.IPAddr, addr+"/") {
				continue
			}
			if vhid == "" {
				return fmt.Errorf("%s still configured on %s", addr, row.Device)
			}
			if ip.Vhid != vhid || ip.AdvBase != advbase || ip.AdvSkew != advskew || ip.Peer != peer {
				return fmt.Errorf("live CARP on %s: vhid=%s advbase=%s advskew=%s peer=%s, want %s/%s/%s/%s",
					addr, ip.Vhid, ip.AdvBase, ip.AdvSkew, ip.Peer, vhid, advbase, advskew, peer)
			}
			return nil
		}
	}
	if vhid != "" {
		return fmt.Errorf("%s not found on any interface", addr)
	}
	return nil
}

// An empty peer leaves the attribute out of the config.
func testAccVipCarpResourceConfig(addr, password string, advbase, advskew int, peer string) string {
	peerLine := ""
	if peer != "" {
		peerLine = fmt.Sprintf("peer        = %q", peer)
	}
	return fmt.Sprintf(`
resource "opnsense_interfaces_vip" "test" {
  mode        = "carp"
  interface   = "wan"
  network     = "%[1]s/24"
  description = "tf-acc CARP VIP"
  password    = %[2]q
  vhid        = 213
  advbase     = %[3]d
  advskew     = %[4]d
  %[5]s
}

data "opnsense_interfaces_vip" "test" {
  id = opnsense_interfaces_vip.test.id
}
`, addr, password, advbase, advskew, peerLine)
}
