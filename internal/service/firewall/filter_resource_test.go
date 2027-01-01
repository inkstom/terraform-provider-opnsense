package firewall_test

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccFirewallFilterResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccFirewallFilterResourceConfigMinimal("wan", "pass", "in", "any"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "sequence", "1"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "interface.interface.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "interface.interface.*", "wan"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.action", "pass"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.direction", "in"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.protocol", "any"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.quick", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.log", "false"),
					resource.TestCheckResourceAttrSet("opnsense_firewall_filter.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_firewall_filter.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccFirewallFilterResourceConfigMinimalUpdated("wan", "block", "out", "TCP", "Updated minimal filter"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "description", "Updated minimal filter"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "interface.interface.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "interface.interface.*", "wan"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.action", "block"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.direction", "out"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.protocol", "TCP"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.log", "true"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccFirewallFilterResource_HTTPS(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccFirewallFilterResourceConfigHTTPS("192.168.1.100", "https", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "sequence", "100"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "description", "Allow HTTPS traffic to web server"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "categories.#", "1"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "interface.interface.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "interface.interface.*", "wan"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.quick", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.action", "pass"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.direction", "in"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.protocol", "TCP"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.source.net", "any"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.destination.net", "192.168.1.100"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.destination.port", "https"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.log", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.type", "keep"),
					resource.TestCheckResourceAttrSet("opnsense_firewall_filter.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_firewall_filter.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccFirewallFilterResourceConfigHTTPS("192.168.1.200", "80", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.destination.net", "192.168.1.200"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.destination.port", "80"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.log", "false"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccFirewallFilterResource_ICMP(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccFirewallFilterResourceConfigICMP([]string{"echoreq", "echorep"}),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "description", "Allow ICMP echo request and reply"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "interface.interface.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "interface.interface.*", "wan"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.action", "pass"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.direction", "in"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.protocol", "ICMP"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.icmp_type.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "filter.icmp_type.*", "echoreq"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "filter.icmp_type.*", "echorep"),
					resource.TestCheckResourceAttrSet("opnsense_firewall_filter.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_firewall_filter.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccFirewallFilterResourceConfigICMP([]string{"unreach", "timex"}),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.icmp_type.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "filter.icmp_type.*", "unreach"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "filter.icmp_type.*", "timex"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccFirewallFilterResource_Comprehensive(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccFirewallFilterResourceConfigComprehensive(
					"192.168.1.0/24",
					"1024-65535",
					"10.0.0.10",
					"https",
					3600,
					60000,
					120000,
					10000,
					"webtraffic",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "sequence", "200"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "no_xmlrpc_sync", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "description", "Comprehensive example with all attributes"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "categories.#", "1"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "interface.invert", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "interface.interface.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "interface.interface.*", "wan"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.quick", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.action", "pass"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.allow_options", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.direction", "in"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.ip_protocol", "inet"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.protocol", "TCP"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.source.invert", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.source.net", "192.168.1.0/24"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.source.port", "1024-65535"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.destination.invert", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.destination.net", "10.0.0.10"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.destination.port", "https"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.log", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.tcp_flags.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "filter.tcp_flags.*", "syn"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "filter.tcp_flags.*", "ack"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.tcp_flags_out_of.#", "4"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "filter.tcp_flags_out_of.*", "syn"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "filter.tcp_flags_out_of.*", "ack"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "filter.tcp_flags_out_of.*", "fin"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_filter.test", "filter.tcp_flags_out_of.*", "rst"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.type", "keep"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.policy", ""),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.timeout", "3600"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.adaptive_timeouts.start", "60000"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.adaptive_timeouts.end", "120000"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.max.states", "10000"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.max.source_nodes", "1000"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.max.source_states", "500"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.max.source_connections", "100"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.max.new_connections.count", "10"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.max.new_connections.seconds", "10"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.overload_table", ""),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.no_pfsync", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "traffic_shaping.shaper", ""),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "traffic_shaping.reverse_shaper", ""),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "source_routing.gateway", ""),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "source_routing.disable_reply_to", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "source_routing.reply_to", ""),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "priority.match", "-1"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "priority.set", "3"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "priority.low_delay_set", "4"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "priority.match_tos", "lowdelay"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "internal_tagging.set_local", "webtraffic"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "internal_tagging.match_local", ""),
					resource.TestCheckResourceAttrSet("opnsense_firewall_filter.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_firewall_filter.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccFirewallFilterResourceConfigComprehensive(
					"192.168.2.0/24",
					"2048-65535",
					"10.0.0.20",
					"http",
					7200,
					80000,
					150000,
					20000,
					"updated_tag",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.source.net", "192.168.2.0/24"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.source.port", "2048-65535"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.destination.net", "10.0.0.20"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.destination.port", "http"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.timeout", "7200"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.adaptive_timeouts.start", "80000"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.adaptive_timeouts.end", "150000"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "stateful_firewall.max.states", "20000"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "internal_tagging.set_local", "updated_tag"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccFirewallFilterResource_Floating(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create floating rule (empty interface list)
			{
				Config: testAccFirewallFilterResourceConfigFloating("pass", "in", "any"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "interface.interface.#", "0"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.action", "pass"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.direction", "in"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.protocol", "any"),
					resource.TestCheckResourceAttrSet("opnsense_firewall_filter.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_firewall_filter.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update floating rule
			{
				Config: testAccFirewallFilterResourceConfigFloating("block", "out", "TCP"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "interface.interface.#", "0"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.action", "block"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.direction", "out"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.protocol", "TCP"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccFirewallFilterResource_DirectionAny(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create with direction "any"
			{
				Config: testAccFirewallFilterResourceConfigMinimal("wan", "pass", "any", "any"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.direction", "any"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.action", "pass"),
					resource.TestCheckResourceAttrSet("opnsense_firewall_filter.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_firewall_filter.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update from direction "any" to "in"
			{
				Config: testAccFirewallFilterResourceConfigMinimal("wan", "pass", "in", "any"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.direction", "in"),
				),
			},
			// Update from direction "in" to "any"
			{
				Config: testAccFirewallFilterResourceConfigMinimal("wan", "block", "any", "TCP"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.direction", "any"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.action", "block"),
					resource.TestCheckResourceAttr("opnsense_firewall_filter.test", "filter.protocol", "TCP"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

// Helper functions to generate test configurations

func testAccFirewallFilterResourceConfigFloating(action, direction, protocol string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_filter" "test" {
  interface = {
    interface = []
  }

  filter = {
    action    = %[1]q
    direction = %[2]q
    protocol  = %[3]q
  }
}
`, action, direction, protocol)
}

func testAccFirewallFilterResourceConfigMinimal(iface, action, direction, protocol string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_filter" "test" {
  interface = {
    interface = [%[1]q]
  }

  filter = {
    action    = %[2]q
    direction = %[3]q
    protocol  = %[4]q
  }
}
`, iface, action, direction, protocol)
}

func testAccFirewallFilterResourceConfigMinimalUpdated(iface, action, direction, protocol, description string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_filter" "test" {
  description = %[5]q

  interface = {
    interface = [%[1]q]
  }

  filter = {
    action    = %[2]q
    direction = %[3]q
    protocol  = %[4]q
    log       = true
  }
}
`, iface, action, direction, protocol, description)
}

func testAccFirewallFilterResourceConfigHTTPS(destNet, destPort string, log bool) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_category" "test" {
  name = "Test Category"
}

resource "opnsense_firewall_filter" "test" {
  enabled     = true
  sequence    = 100
  description = "Allow HTTPS traffic to web server"

  categories = [
    opnsense_firewall_category.test.id,
  ]

  interface = {
    interface = ["wan"]
  }

  filter = {
    quick     = true
    action    = "pass"
    direction = "in"
    protocol  = "TCP"

    source = {
      net = "any"
    }

    destination = {
      net  = %[1]q
      port = %[2]q
    }

    log = %[3]t
  }

  stateful_firewall = {
    type = "keep"
  }
}
`, destNet, destPort, log)
}

func testAccFirewallFilterResourceConfigICMP(icmpTypes []string) string {
	icmpTypeList := ""
	for i, icmpType := range icmpTypes {
		if i > 0 {
			icmpTypeList += ", "
		}
		icmpTypeList += fmt.Sprintf("%q", icmpType)
	}

	return fmt.Sprintf(`
resource "opnsense_firewall_filter" "test" {
  description = "Allow ICMP echo request and reply"

  interface = {
    interface = ["wan"]
  }

  filter = {
    action    = "pass"
    direction = "in"
    protocol  = "ICMP"
	icmp_type = [%s]
  }
}
`, icmpTypeList)
}

func testAccFirewallFilterResourceConfigComprehensive(
	sourceNet, sourcePort, destNet, destPort string,
	timeout, adaptiveStart, adaptiveEnd, maxStates int,
	tag string,
) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_category" "test" {
  name = "Test Category"
}

resource "opnsense_firewall_filter" "test" {
  enabled        = true
  sequence       = 200
  no_xmlrpc_sync = false
  description    = "Comprehensive example with all attributes"

  categories = [
    opnsense_firewall_category.test.id,
  ]

  interface = {
    invert = false
    interface = [
      "wan",
    ]
  }

  filter = {
    quick         = true
    action        = "pass"
    allow_options = false
    direction     = "in"
    ip_protocol   = "inet"
    protocol      = "TCP"

    source = {
      invert = false
      net    = %[1]q
      port   = %[2]q
    }

    destination = {
      invert = false
      net    = %[3]q
      port   = %[4]q
    }

    log = true

    tcp_flags = [
      "syn",
      "ack",
    ]

    tcp_flags_out_of = [
      "syn",
      "ack",
      "fin",
      "rst",
    ]

    schedule = ""
  }

  stateful_firewall = {
    type    = "keep"
    policy  = ""
    timeout = %[5]d

    adaptive_timeouts = {
      start = %[6]d
      end   = %[7]d
    }

    max = {
      states             = %[8]d
      source_nodes       = 1000
      source_states      = 500
      source_connections = 100

      new_connections = {
        count   = 10
        seconds = 10
      }
    }

    overload_table = ""
    no_pfsync      = false
  }

  traffic_shaping = {
    shaper         = ""
    reverse_shaper = ""
  }

  source_routing = {
    gateway          = ""
    disable_reply_to = false
    reply_to         = ""
  }

  priority = {
    match         = -1
    set           = 3
    low_delay_set = 4
    match_tos     = "lowdelay"
  }

  internal_tagging = {
    set_local   = %[9]q
    match_local = ""
  }
}
`, sourceNet, sourcePort, destNet, destPort, timeout, adaptiveStart, adaptiveEnd, maxStates, tag)
}

// tcp_flags_any (OPNsense 26.7+) must reach pf as `flags any`, and clearing it
// must bring back the default `flags S/SA` (#194).
func TestAccFirewallFilterResource_TCPFlagsAny(t *testing.T) {
	const name = "opnsense_firewall_filter.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallFilterResourceConfigTCPFlagsAny("true"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "filter.tcp_flags_any", "true"),
					testAccCheckPfRule(name, []string{"flags any"}, nil),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccFirewallFilterResourceConfigTCPFlagsAny("false"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "filter.tcp_flags_any", "false"),
					testAccCheckPfRule(name, []string{"flags S/SA"}, nil),
				),
			},
			{
				// Unset keeps the firewall's value.
				Config: testAccFirewallFilterResourceConfigTCPFlagsAny("null"),
				Check:  resource.TestCheckResourceAttr(name, "filter.tcp_flags_any", "false"),
			},
		},
	})
}

func testAccFirewallFilterResourceConfigTCPFlagsAny(flagsAny string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_filter" "test" {
  description = "tfacc tcp_flags_any"
  interface = {
    interface = ["wan"]
  }
  filter = {
    action        = "pass"
    direction     = "in"
    protocol      = "TCP"
    tcp_flags_any = %s
    source = {
      net = "192.0.2.10"
    }
    destination = {
      net  = "198.51.100.0/24"
      port = "8443"
    }
  }
}
`, flagsAny)
}

// testAccCheckPfRule finds the loaded pf rules labelled with the resource's
// UUID (one rule can expand to several) and checks that their text contains
// every string in want and none in absent.
func testAccCheckPfRule(name string, want, absent []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("%s not found", name)
		}
		return testAccCheckPfRules("filter rules", `label "`+rs.Primary.ID+`"`, want, absent)
	}
}

// testAccCheckPfRules checks the loaded pf rules of a section that contain
// match (NAT rules carry no label, so match on an address).
func testAccCheckPfRules(section, match string, want, absent []string) error {
	rules, err := testAccLoadedPfRules(section)
	if err != nil {
		return err
	}
	var text string
	for _, rule := range rules {
		if strings.Contains(rule, match) {
			text += rule + "\n"
		}
	}
	if text == "" {
		return fmt.Errorf("no loaded pf %s with %s", section, match)
	}
	for _, w := range want {
		if !strings.Contains(text, w) {
			return fmt.Errorf("pf rules %q do not contain %q", text, w)
		}
	}
	for _, a := range absent {
		if strings.Contains(text, a) {
			return fmt.Errorf("pf rules %q still contain %q", text, a)
		}
	}
	return nil
}

// testAccLoadedPfRules lists the loaded pf rules of a section ("filter rules"
// or "nat rules") from diagnostics/firewall/pf_statistics.
func testAccLoadedPfRules(section string) ([]string, error) {
	req, err := http.NewRequest(http.MethodGet, os.Getenv("OPNSENSE_URI")+"/api/diagnostics/firewall/pf_statistics/rules", nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(os.Getenv("OPNSENSE_API_KEY"), os.Getenv("OPNSENSE_API_SECRET"))
	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true"},
	}}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var stats struct {
		Rules map[string]map[string]json.RawMessage `json:"rules"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return nil, err
	}
	var rules []string
	for rule := range stats.Rules[section] {
		rules = append(rules, rule)
	}
	return rules, nil
}

// icmp6_type, divert_to and the UDP state timeouts exist on every CI version;
// the pf check proves they reach the loaded ruleset and clearing removes them.
func TestAccFirewallFilterResource_ICMP6DivertUDPTimeouts(t *testing.T) {
	const name = "opnsense_firewall_filter.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallFilterResourceConfigICMP6(`["echoreq"]`, "8000", `
  stateful_firewall = {
    udp_first_timeout    = 11
    udp_single_timeout   = 12
    udp_multiple_timeout = 13
  }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "filter.icmp6_type.#", "1"),
					resource.TestCheckTypeSetElemAttr(name, "filter.icmp6_type.*", "echoreq"),
					resource.TestCheckResourceAttr(name, "filter.divert_to", "8000"),
					resource.TestCheckResourceAttr(name, "stateful_firewall.udp_first_timeout", "11"),
					resource.TestCheckResourceAttr(name, "stateful_firewall.udp_single_timeout", "12"),
					resource.TestCheckResourceAttr(name, "stateful_firewall.udp_multiple_timeout", "13"),
					testAccCheckPfRule(name, []string{"icmp6-type echoreq", "divert-to", "8000", "udp.first 11", "udp.single 12", "udp.multiple 13"}, nil),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccFirewallFilterResourceConfigICMP6(`["echoreq", "neighbrsol"]`, "", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "filter.icmp6_type.#", "2"),
					resource.TestCheckTypeSetElemAttr(name, "filter.icmp6_type.*", "neighbrsol"),
					resource.TestCheckResourceAttr(name, "filter.divert_to", ""),
					resource.TestCheckResourceAttr(name, "stateful_firewall.udp_first_timeout", "-1"),
					resource.TestCheckResourceAttr(name, "stateful_firewall.udp_single_timeout", "-1"),
					resource.TestCheckResourceAttr(name, "stateful_firewall.udp_multiple_timeout", "-1"),
					testAccCheckPfRule(name, []string{"icmp6-type neighbrsol"}, []string{"divert-to", "udp.first", "udp.single", "udp.multiple"}),
				),
			},
		},
	})
}

func testAccFirewallFilterResourceConfigICMP6(icmp6Types, divertTo, stateful string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_filter" "test" {
  description = "tfacc icmp6 divert udp"
  interface = {
    interface = ["wan"]
  }
  filter = {
    action      = "pass"
    direction   = "in"
    ip_protocol = "inet6"
    protocol    = "IPV6-ICMP"
    icmp6_type  = %s
    divert_to   = %q
    source = {
      net = "2001:db8::/64"
    }
    destination = {
      net = "2001:db8:1::/64"
    }
  }
%s
}
`, icmp6Types, divertTo, stateful)
}

// received_on (26.7.3), rate_limiting (26.7.2) and note (26.7.4). received_on
// and note keep the firewall's value when unset (UseStateForUnknown).
func TestAccFirewallFilterResource_ReceivedOnRateLimitingNote(t *testing.T) {
	const name = "opnsense_firewall_filter.test"
	set := `
  note = "tfacc why"
  rate_limiting = {
    packets = 100
    seconds = 10
  }`
	receivedOn := `
    received_on        = ["wan"]
    received_on_invert = true`
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7.4") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallFilterResourceConfigReceivedOn("tfacc received_on", receivedOn, set),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "interface.received_on.#", "1"),
					resource.TestCheckTypeSetElemAttr(name, "interface.received_on.*", "wan"),
					resource.TestCheckResourceAttr(name, "interface.received_on_invert", "true"),
					resource.TestCheckResourceAttr(name, "rate_limiting.packets", "100"),
					resource.TestCheckResourceAttr(name, "rate_limiting.seconds", "10"),
					resource.TestCheckResourceAttr(name, "note", "tfacc why"),
					testAccCheckPfRule(name, []string{"!received-on ", "max-pkt-rate 100/10"}, nil),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Dropping the 26.7.x attributes while another attribute changes keeps their values.
				Config: testAccFirewallFilterResourceConfigReceivedOn("tfacc received_on unset", "", `
  rate_limiting = {
    packets = 100
    seconds = 10
  }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue(name, tfjsonpath.New("note"), knownvalue.StringExact("tfacc why")),
						plancheck.ExpectKnownValue(name, tfjsonpath.New("interface").AtMapKey("received_on"),
							knownvalue.SetExact([]knownvalue.Check{knownvalue.StringExact("wan")})),
						plancheck.ExpectKnownValue(name, tfjsonpath.New("interface").AtMapKey("received_on_invert"), knownvalue.Bool(true)),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "interface.received_on.#", "1"),
					resource.TestCheckResourceAttr(name, "note", "tfacc why"),
					testAccCheckPfRule(name, []string{"!received-on "}, nil),
				),
			},
			{
				Config: testAccFirewallFilterResourceConfigReceivedOn("tfacc received_on cleared", `
    received_on        = []
    received_on_invert = false`, `
  note = ""`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "interface.received_on.#", "0"),
					resource.TestCheckResourceAttr(name, "interface.received_on_invert", "false"),
					resource.TestCheckResourceAttr(name, "rate_limiting.packets", "-1"),
					resource.TestCheckResourceAttr(name, "rate_limiting.seconds", "-1"),
					resource.TestCheckResourceAttr(name, "note", ""),
					testAccCheckPfRule(name, nil, []string{"received-on", "max-pkt-rate"}),
				),
			},
		},
	})
}

func testAccFirewallFilterResourceConfigReceivedOn(description, receivedOn, extra string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_filter" "test" {
  description = %q
  interface = {
    interface = ["wan"]%s
  }
  filter = {
    action    = "pass"
    direction = "out"
    protocol  = "TCP"
    source = {
      net = "192.0.2.10"
    }
    destination = {
      net  = "198.51.100.0/24"
      port = "8443"
    }
  }
%s
}
`, description, receivedOn, extra)
}
