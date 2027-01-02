package proxy_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const pacRuleDeps = `
resource "opnsense_web_proxy_pac_proxy" "a" {
  name       = "tfacc-rule-a"
  proxy_type = "PROXY"
  url        = "192.0.2.10:3128"
}

resource "opnsense_web_proxy_pac_proxy" "b" {
  name       = "tfacc-rule-b"
  proxy_type = "DIRECT"
}

resource "opnsense_web_proxy_pac_match" "host" {
  name       = "tfacc-rule-host"
  match_type = "hostname_matches"
  hostname   = "*.example.com"
}

resource "opnsense_web_proxy_pac_match" "net" {
  name       = "tfacc-rule-net"
  match_type = "destination_in_net"
  network    = "192.0.2.0/24"
}
`

// The PAC file is served by the web GUI, not the API, so the check is
// read-back plus a successful reconfigure. The update reverses the proxy
// order, which OPNsense keeps.
func TestAccWebProxyPacRuleResource(t *testing.T) {
	proxyPreCheck(t)
	const typ = "opnsense_web_proxy_pac_rule"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: objectConfig(typ, `enabled     = false
  description = "tfacc rule"
  matches     = [opnsense_web_proxy_pac_match.host.id, opnsense_web_proxy_pac_match.net.id]
  join_type   = "or"
  match_type  = "unless"
  proxies     = [opnsense_web_proxy_pac_proxy.a.id, opnsense_web_proxy_pac_proxy.b.id]`, pacRuleDeps),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "false"),
					resource.TestCheckResourceAttr(typ+".test", "description", "tfacc rule"),
					resource.TestCheckResourceAttr(typ+".test", "matches.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(typ+".test", "matches.*", "opnsense_web_proxy_pac_match.net", "id"),
					resource.TestCheckResourceAttr(typ+".test", "join_type", "or"),
					resource.TestCheckResourceAttr(typ+".test", "match_type", "unless"),
					resource.TestCheckResourceAttrPair(typ+".test", "proxies.0", "opnsense_web_proxy_pac_proxy.a", "id"),
					resource.TestCheckResourceAttrPair(typ+".test", "proxies.1", "opnsense_web_proxy_pac_proxy.b", "id"),
					acctest.DataSourcePairs(typ),
				),
			},
			{
				ResourceName:      typ + ".test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Every optional attribute omitted: defaults must read back without a diff.
			{
				Config: objectConfig(typ, `matches    = [opnsense_web_proxy_pac_match.host.id]
  join_type  = "and"
  match_type = "if"
  proxies    = [opnsense_web_proxy_pac_proxy.b.id, opnsense_web_proxy_pac_proxy.a.id]`, pacRuleDeps),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "true"),
					resource.TestCheckResourceAttr(typ+".test", "description", ""),
					resource.TestCheckResourceAttr(typ+".test", "matches.#", "1"),
					resource.TestCheckResourceAttr(typ+".test", "join_type", "and"),
					resource.TestCheckResourceAttr(typ+".test", "match_type", "if"),
					resource.TestCheckResourceAttrPair(typ+".test", "proxies.0", "opnsense_web_proxy_pac_proxy.b", "id"),
					resource.TestCheckResourceAttrPair(typ+".test", "proxies.1", "opnsense_web_proxy_pac_proxy.a", "id"),
					acctest.DataSourcePairs(typ),
				),
			},
		},
	})
}

func TestAccWebProxyPacRuleDataSource_NotFound(t *testing.T) {
	proxyPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps:                    []resource.TestStep{notFoundStep("opnsense_web_proxy_pac_rule")},
	})
}
