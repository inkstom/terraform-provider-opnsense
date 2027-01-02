package firewall_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// note (the rule audit field, OPNsense 26.7.4 and later) on the NAT rule
// types. Each config is a format string taking the description and the note line.
// opnsense_firewall_filter covers note in its own test.
func TestAccFirewallRuleNote(t *testing.T) {
	configs := map[string]string{
		"opnsense_firewall_nat_npt": `
resource "opnsense_firewall_nat_npt" "test" {
  enabled         = false
  interface       = "wan"
  internal_prefix = "fd00:3::/64"
  external_prefix = "2001:db8:5::/64"
  description     = %q
%s
}
`,
		"opnsense_firewall_nat_one_to_one": `
resource "opnsense_firewall_nat_one_to_one" "test" {
  enabled      = false
  external_net = "198.51.100.40/32"
  source = {
    net = "192.0.2.40/32"
  }
  description = %q
%s
}
`,
		"opnsense_firewall_nat": `
resource "opnsense_firewall_nat" "test" {
  enabled     = false
  interface   = "wan"
  protocol    = "any"
  description = %q
  source = {
    net = "192.0.2.0/24"
  }
  target = {
    ip = "wanip"
  }
%s
}
`,
		"opnsense_firewall_nat_port_forward": `
resource "opnsense_firewall_nat_port_forward" "test" {
  enabled   = false
  interface = ["wan"]
  protocol  = "tcp"
  destination = {
    net  = "198.51.100.22"
    port = "8080"
  }
  target = {
    ip   = "192.0.2.22"
    port = "80"
  }
  description = %q
%s
}
`,
	}
	for typ, config := range configs {
		t.Run(typ, func(t *testing.T) {
			name := typ + ".test"
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7.4") },
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config: fmt.Sprintf(config, "tfacc note", `  note = "tfacc why"`),
						Check:  resource.TestCheckResourceAttr(name, "note", "tfacc why"),
					},
					{
						ResourceName:      name,
						ImportState:       true,
						ImportStateVerify: true,
					},
					{
						// Dropping note while another attribute changes keeps it.
						Config: fmt.Sprintf(config, "tfacc note unset", ""),
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{
								plancheck.ExpectKnownValue(name, tfjsonpath.New("note"), knownvalue.StringExact("tfacc why")),
							},
						},
						Check: resource.TestCheckResourceAttr(name, "note", "tfacc why"),
					},
					{
						Config: fmt.Sprintf(config, "tfacc note cleared", `  note = ""`),
						Check:  resource.TestCheckResourceAttr(name, "note", ""),
					},
				},
			})
		})
	}
}
