package dnscryptproxy_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// dnscrypt-proxy stays disabled throughout: enabled, it would take over DNS
// ports on the shared VM. The test proves read-back and a successful
// reconfigure; the last step puts the test VM's plugin defaults back.
func TestAccDnscryptProxySettingsResource(t *testing.T) {
	dnscryptPreCheck(t)
	restore := acctest.SnapshotSettings(t, "dnscryptproxy/general/get", "dnscryptproxy/general/set", "dnscryptproxy/service/reconfigure")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             restore,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_dnscrypt_proxy_settings" "test" {}`,
				ResourceName:       "opnsense_dnscrypt_proxy_settings.test",
				ImportState:        true,
				ImportStateId:      "dnscrypt_proxy_settings",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_dnscrypt_proxy_settings" "test" {
  enabled                 = false
  listen_addresses        = ["127.0.0.1:5354", "[::1]:5354"]
  allow_privileged_ports  = false
  max_clients             = 100
  ipv4_servers            = false
  ipv6_servers            = true
  dnscrypt_servers        = false
  doh_servers             = false
  odoh_servers            = true
  require_dnssec          = true
  require_nolog           = false
  require_nofilter        = true
  force_tcp               = true
  proxy                   = "127.0.0.1:9050"
  timeout                 = 3000
  keepalive               = 60
  cert_refresh_delay      = 120
  dnscrypt_ephemeral_keys = true
  tls_session_tickets     = false
  fallback_resolver       = "192.0.2.53:53"
  block_ipv6              = true
  cache                   = false
  cache_size              = 1024
  cache_min_ttl           = 300
  cache_max_ttl           = 43200
  cache_neg_min_ttl       = 30
  cache_neg_max_ttl       = 300
  server_list             = ["tfacc-a", "tfacc-b"]
  query_logs              = false
  disabled_server_list    = ["tfacc-c"]
  relay_list              = ["tfacc-relay"]
}

data "opnsense_dnscrypt_proxy_settings" "test" {
  depends_on = [opnsense_dnscrypt_proxy_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "listen_addresses.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_dnscrypt_proxy_settings.test", "listen_addresses.*", "[::1]:5354"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "allow_privileged_ports", "false"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "max_clients", "100"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "ipv6_servers", "true"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "odoh_servers", "true"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "proxy", "127.0.0.1:9050"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "timeout", "3000"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "tls_session_tickets", "false"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "fallback_resolver", "192.0.2.53:53"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "cache_neg_max_ttl", "300"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "server_list.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_dnscrypt_proxy_settings.test", "disabled_server_list.*", "tfacc-c"),
					resource.TestCheckTypeSetElemAttr("opnsense_dnscrypt_proxy_settings.test", "relay_list.*", "tfacc-relay"),
					acctest.DataSourcePairs("opnsense_dnscrypt_proxy_settings"),
					testAccCheckDnscryptStatus("disabled"),
				),
			},
			{
				Config: `
resource "opnsense_dnscrypt_proxy_settings" "test" {
  enabled                 = false
  listen_addresses        = ["0.0.0.0:5353"]
  allow_privileged_ports  = true
  max_clients             = 250
  ipv4_servers            = true
  ipv6_servers            = false
  dnscrypt_servers        = true
  doh_servers             = true
  odoh_servers            = false
  require_dnssec          = false
  require_nolog           = true
  require_nofilter        = false
  force_tcp               = false
  proxy                   = ""
  timeout                 = 2500
  keepalive               = 30
  cert_refresh_delay      = 240
  dnscrypt_ephemeral_keys = false
  tls_session_tickets     = true
  fallback_resolver       = "9.9.9.9:53"
  block_ipv6              = false
  cache                   = true
  cache_size              = 512
  cache_min_ttl           = 600
  cache_max_ttl           = 86400
  cache_neg_min_ttl       = 60
  cache_neg_max_ttl       = 600
  server_list             = []
  query_logs              = true
  disabled_server_list    = []
  relay_list              = []
}

data "opnsense_dnscrypt_proxy_settings" "test" {
  depends_on = [opnsense_dnscrypt_proxy_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "listen_addresses.#", "1"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "tls_session_tickets", "true"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "server_list.#", "0"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_settings.test", "proxy", ""),
					acctest.DataSourcePairs("opnsense_dnscrypt_proxy_settings"),
					testAccCheckDnscryptStatus("disabled"),
				),
			},
		},
	})
}

func TestAccDnscryptProxySettingsResource_CreateBlocked(t *testing.T) {
	dnscryptPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_dnscrypt_proxy_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
