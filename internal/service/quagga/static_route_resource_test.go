package quagga_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Runs staticd with the route, so FRR renders it; CheckDestroy switches
// staticd and FRR off again.
func TestAccQuaggaStaticRouteResource(t *testing.T) {
	quaggaPreCheck(t)

	rt := "opnsense_quagga_static_route.test"
	pairs := acctest.DataSourcePairs("opnsense_quagga_static_route", "bfd", "enabled", "gateway", "interface", "network")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccDisableFRR("static"),
		Steps: []resource.TestStep{
			{
				Config: testAccQuaggaStaticRouteConfig(`
  network = "198.51.100.0/24"
  gateway = "192.0.2.254"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(rt, "enabled", "true"),
					resource.TestCheckResourceAttr(rt, "network", "198.51.100.0/24"),
					resource.TestCheckResourceAttr(rt, "interface", ""),
					resource.TestCheckResourceAttr(rt, "bfd", "false"),
					pairs,
					testAccCheckFRRRunningConfig("ip route 198.51.100.0/24 192.0.2.254"),
				),
			},
			{ResourceName: rt, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccQuaggaStaticRouteConfig(`
  enabled   = false
  network   = "2001:db8:1::/48"
  gateway   = "2001:db8::1"
  interface = "lo0"
  bfd       = true`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(rt, "enabled", "false"),
					resource.TestCheckResourceAttr(rt, "network", "2001:db8:1::/48"),
					resource.TestCheckResourceAttr(rt, "interface", "lo0"),
					resource.TestCheckResourceAttr(rt, "bfd", "true"),
					pairs,
				),
			},
		},
	})
}

// Only the required attributes (OPNsense also needs a gateway or an
// interface), so null-vs-"" diffs show up as a non-empty plan after apply.
// staticd stays off.
func TestAccQuaggaStaticRouteResource_Minimal(t *testing.T) {
	quaggaPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `resource "opnsense_quagga_static_route" "test" {
  network = "203.0.113.0/24"
  gateway = "192.0.2.254"
}`,
				Check: resource.TestCheckResourceAttr("opnsense_quagga_static_route.test", "interface", ""),
			},
			{ResourceName: "opnsense_quagga_static_route.test", ImportState: true, ImportStateVerify: true},
		},
	})
}

func testAccQuaggaStaticRouteConfig(body string) string {
	return testAccFRREnabledConfig("opnsense_quagga_static.test") + fmt.Sprintf(`
import {
  to = opnsense_quagga_static.test
  id = "quagga_static"
}

resource "opnsense_quagga_static" "test" {
  enabled = true
}

resource "opnsense_quagga_static_route" "test" {%s
}

data "opnsense_quagga_static_route" "test" {
  id = opnsense_quagga_static_route.test.id
}
`, body)
}
