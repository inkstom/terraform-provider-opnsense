package firewall_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccFirewallNatPortForwardBug175_portAlias(t *testing.T) {
	aliasName := "testports_aliasName"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallNatPortForwardBug175_portAlias(aliasName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "source.port", aliasName),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "destination.port", aliasName),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "target.port", aliasName),
				),
			},
		},
	})
}

func testAccFirewallNatPortForwardBug175_portAlias(aliasName string) string {
	return fmt.Sprintf(`
resource "opnsense_firewall_alias" "example_ports" {
  name    = %[1]q
  type    = "port"
  content = ["8080", "8443"]
}

resource "opnsense_firewall_nat_port_forward" "test" {
  interface = ["wan"]
  protocol  = "tcp"

  source = {
    net  = "any"
    port = opnsense_firewall_alias.example_ports.name
  }

  destination = {
    net  = "wanip"
    port = opnsense_firewall_alias.example_ports.name
  }

  target = {
    ip   = "192.168.1.10"
    port = opnsense_firewall_alias.example_ports.name
  }

  description = "Issue 175"
}
`, aliasName)
}

func TestAccFirewallNatPortForwardResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccFirewallNatPortForwardResourceConfig(
					true, false, 100, `["wan"]`, "inet", "tcp",
					"192.168.1.0/24", "1024", false,
					"10.10.10.22/32", "8080", false,
					"192.168.10.10", "80",
					"default", "Testing NAT port forward",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "log", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "sequence", "100"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "interface.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_firewall_nat_port_forward.test", "interface.*", "wan"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "ip_protocol", "inet"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "protocol", "tcp"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "source.net", "192.168.1.0/24"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "source.port", "1024"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "source.invert", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "destination.net", "10.10.10.22/32"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "destination.port", "8080"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "destination.invert", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "target.ip", "192.168.10.10"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "target.port", "80"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "nat_reflection", "default"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "description", "Testing NAT port forward"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "filter_rule", "manual"),
					resource.TestCheckResourceAttrSet("opnsense_firewall_nat_port_forward.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_firewall_nat_port_forward.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccFirewallNatPortForwardResourceConfig(
					false, true, 200, `["wan"]`, "inet", "udp",
					"10.0.0.0/8", "1024-65535", true,
					"10.10.10.23/32", "53", true,
					"192.168.10.20", "53",
					"enable", "Updated NAT_port-forward: v2",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "log", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "sequence", "200"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "protocol", "udp"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "source.net", "10.0.0.0/8"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "source.port", "1024-65535"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "source.invert", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "destination.net", "10.10.10.23/32"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "destination.port", "53"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "destination.invert", "true"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "target.ip", "192.168.10.20"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "target.port", "53"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "nat_reflection", "enable"),
					resource.TestCheckResourceAttr("opnsense_firewall_nat_port_forward.test", "description", "Updated NAT_port-forward: v2"),
					resource.TestCheckResourceAttrSet("opnsense_firewall_nat_port_forward.test", "id"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

// TestAccFirewallNatPortForwardReflectionResource exercises all three
// nat_reflection values so the schema-to-API mapping (default -> "",
// enable -> "purenat", disable -> "disable") is covered end-to-end.
// An ImportStateVerify step is included to confirm the purenat <-> enable
// round-trip survives a state import.
func TestAccFirewallNatPortForwardReflectionResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallNatPortForwardResourceConfig(
					true, false, 1, `["wan"]`, "inet", "tcp",
					"", "", false,
					"10.10.10.30/32", "4443", false,
					"192.168.10.30", "443",
					"default", "NAT reflection default",
				),
				Check: resource.TestCheckResourceAttr(
					"opnsense_firewall_nat_port_forward.test", "nat_reflection", "default",
				),
			},
			{
				Config: testAccFirewallNatPortForwardResourceConfig(
					true, false, 1, `["wan"]`, "inet", "tcp",
					"", "", false,
					"10.10.10.30/32", "4443", false,
					"192.168.10.30", "443",
					"enable", "NAT reflection enable",
				),
				Check: resource.TestCheckResourceAttr(
					"opnsense_firewall_nat_port_forward.test", "nat_reflection", "enable",
				),
			},
			// ImportStateVerify confirms the purenat <-> enable mapping
			// survives an import (i.e. the API value round-trips correctly).
			{
				ResourceName:      "opnsense_firewall_nat_port_forward.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccFirewallNatPortForwardResourceConfig(
					true, false, 1, `["wan"]`, "inet", "tcp",
					"", "", false,
					"10.10.10.30/32", "4443", false,
					"192.168.10.30", "443",
					"disable", "NAT reflection disable",
				),
				Check: resource.TestCheckResourceAttr(
					"opnsense_firewall_nat_port_forward.test", "nat_reflection", "disable",
				),
			},
		},
	})
}

// testAccFirewallNatPortForwardResourceConfig builds a NAT port forward HCL
// block. If sourceNet is empty the source block is omitted so the resource
// defaults apply (avoids the empty-string regex validator on source.port).
func testAccFirewallNatPortForwardResourceConfig(
	enabled, log bool,
	sequence int64,
	iface, ipProtocol, protocol,
	sourceNet, sourcePort string, sourceInvert bool,
	destNet, destPort string, destInvert bool,
	targetIP, targetPort,
	natReflection, description string,
) string {
	sourceBlock := ""
	if sourceNet != "" {
		sourceBlock = fmt.Sprintf(`
  source = {
    net    = %q
    port   = %q
    invert = %t
  }`, sourceNet, sourcePort, sourceInvert)
	}

	return fmt.Sprintf(`
resource "opnsense_firewall_nat_port_forward" "test" {
  enabled     = %[1]t
  log         = %[2]t
  sequence    = %[3]d
  interface   = %[4]s
  ip_protocol = %[5]q
  protocol    = %[6]q%[7]s
  destination = {
    net    = %[8]q
    port   = %[9]q
    invert = %[10]t
  }
  target = {
    ip   = %[11]q
    port = %[12]q
  }
  nat_reflection = %[13]q
  description    = %[14]q
}
`,
		enabled, log, sequence,
		iface, ipProtocol, protocol,
		sourceBlock,
		destNet, destPort, destInvert,
		targetIP, targetPort,
		natReflection, description,
	)
}

func TestAccFirewallNatPortForwardDataSource(t *testing.T) {
	const rs, ds = "opnsense_firewall_nat_port_forward.test", "data.opnsense_firewall_nat_port_forward.test"
	checks := []resource.TestCheckFunc{}
	for _, a := range []string{"enabled", "log", "sequence", "interface.#", "interface.0", "ip_protocol", "protocol",
		"source.net", "source.port", "source.invert", "destination.net", "destination.port", "destination.invert",
		"target.ip", "target.port", "nat_reflection", "description",
		"disable_redirect", "pool_options", "set_local_tag", "match_local_tag", "filter_rule", "note"} {
		checks = append(checks, resource.TestCheckResourceAttrPair(ds, a, rs, a))
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallNatPortForwardResourceConfig(
					false, true, 200, `["wan"]`, "inet", "udp",
					"10.0.0.0/8", "1024-65535", true,
					"10.10.10.23/32", "53", true,
					"192.168.10.20", "53",
					"enable", "tf-acc data source",
				) + `
data "opnsense_firewall_nat_port_forward" "test" {
  id = opnsense_firewall_nat_port_forward.test.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(checks...),
			},
			{
				Config:      `data "opnsense_firewall_nat_port_forward" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}

// filter_rule, pool_options, the tags and disable_redirect, checked in the
// loaded pf ruleset (rdr rules carry no label, so they are found by address).
func TestAccFirewallNatPortForwardResource_FilterRuleAndTags(t *testing.T) {
	const name = "opnsense_firewall_nat_port_forward.test"
	pfNat := func(want []string, absent ...string) resource.TestCheckFunc {
		return func(*terraform.State) error {
			return testAccCheckPfRules("nat rules", "198.51.100.21", want, absent)
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallNatPortForwardFilterRuleConfig("pass", false, `
  pool_options    = "round-robin"
  set_local_tag   = "tfacc_a"
  match_local_tag = "tfacc_b"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "filter_rule", "pass"),
					resource.TestCheckResourceAttr(name, "disable_redirect", "false"),
					resource.TestCheckResourceAttr(name, "pool_options", "round-robin"),
					resource.TestCheckResourceAttr(name, "set_local_tag", "tfacc_a"),
					resource.TestCheckResourceAttr(name, "match_local_tag", "tfacc_b"),
					pfNat([]string{"rdr pass ", "tagged tfacc_b", "tag tfacc_a", "round-robin"}),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// register adds an automatic filter rule for the target.
				Config: testAccFirewallNatPortForwardFilterRuleConfig("register", false, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "filter_rule", "register"),
					resource.TestCheckResourceAttr(name, "pool_options", ""),
					resource.TestCheckResourceAttr(name, "set_local_tag", ""),
					resource.TestCheckResourceAttr(name, "match_local_tag", ""),
					pfNat([]string{"rdr on "}, "tag tfacc_a", "round-robin", "rdr pass"),
					func(*terraform.State) error {
						return testAccCheckPfRules("filter rules", "192.0.2.21", []string{"pass"}, nil)
					},
				),
			},
			{
				// Unset keeps the firewall's value, also while another attribute changes.
				Config: testAccFirewallNatPortForwardFilterRuleConfig("", false, `
  set_local_tag = "tfacc_c"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue(name, tfjsonpath.New("filter_rule"), knownvalue.StringExact("register")),
					},
				},
				Check: resource.TestCheckResourceAttr(name, "filter_rule", "register"),
			},
			{
				Config: testAccFirewallNatPortForwardFilterRuleConfig("manual", true, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "filter_rule", "manual"),
					resource.TestCheckResourceAttr(name, "disable_redirect", "true"),
					pfNat([]string{"no rdr "}),
				),
			},
		},
	})
}

func testAccFirewallNatPortForwardFilterRuleConfig(filterRule string, disableRedirect bool, extra string) string {
	ip, port := "192.0.2.21", "80"
	if disableRedirect {
		ip, port = "", "" // OPNsense requires an empty target with no rdr
	}
	if filterRule != "" {
		filterRule = fmt.Sprintf("filter_rule = %q", filterRule)
	}
	return fmt.Sprintf(`
resource "opnsense_firewall_nat_port_forward" "test" {
  interface        = ["wan"]
  protocol         = "tcp"
  %s
  disable_redirect = %t%s
  destination = {
    net  = "198.51.100.21"
    port = "8080"
  }
  target = {
    ip   = %[4]q
    port = %[5]q
  }
  description = "tfacc filter rule"
}
`, filterRule, disableRedirect, extra, ip, port)
}
