package haproxy_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test never enables HAProxy: the rendered config is the live check. The
// last step puts the VM's defaults back, and CheckDestroy restores the
// snapshot taken before the test even if a step fails.
func TestAccHAProxySettingsResource(t *testing.T) {
	haproxyPreCheck(t)
	restore := acctest.SnapshotSettings(t, "haproxy/settings/get", "haproxy/settings/set", "haproxy/service/reconfigure")
	const typ = "opnsense_haproxy_settings"

	config := func(body string) string {
		return `
resource "opnsense_haproxy_settings" "test" {
` + body + `
}

data "opnsense_haproxy_settings" "test" {
  depends_on = [opnsense_haproxy_settings.test]
}
`
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             restore,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_haproxy_settings" "test" {}`,
				ResourceName:       typ + ".test",
				ImportState:        true,
				ImportStateId:      "haproxy_settings",
				ImportStatePersist: true,
			},
			{
				Config: config(`
  enabled                 = false
  hard_stop_after         = "90s"
  peers_port1             = 1025
  tuning_buffer_size      = 32768
  tuning_spread_checks    = 3
  tuning_ssl_bind_options = ["no-tls-tickets", "prefer-client-ciphers"]
  defaults_timeout_client = "45s"
  defaults_retries        = 4
  defaults_redispatch     = "1"
  defaults_init_addr      = ["libc", "last"]
  logging_facility        = "local3"
  logging_level           = "notice"
  stats_users             = ["tfacc:tfacc-stats-password"]
  stats_prometheus_bind   = ["127.0.0.1:18404"]
  cache_max_age           = 120`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "id", "haproxy_settings"),
					resource.TestCheckResourceAttr(typ+".test", "defaults_redispatch", "1"),
					resource.TestCheckResourceAttr(typ+".test", "tuning_ssl_bind_options.#", "2"),
					resource.TestCheckResourceAttr(typ+".test", "defaults_init_addr.0", "libc"),
					resource.TestCheckTypeSetElemAttr(typ+".test", "stats_users.*", "tfacc:tfacc-stats-password"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr(typ+".test", "tuning_max_dh_size", "2048"),
					resource.TestCheckResourceAttr(typ+".test", "stats_port", "8822"),
					// The data source reads init_addr in OPNsense's option order.
					testAccCheckHAProxyDataSource(typ+".test", "defaults_init_addr."),
					testAccCheckHAProxyConfig(false, `^ hard-stop-after 90s$`, `^ tune.bufsize 32768$`, `^ spread-checks 3$`,
						`^ timeout client 45s$`, `^ retries 4$`, `^ option redispatch 1$`, `^ default-server init-addr libc,last$`, ` local3 notice$`),
				),
			},
			{
				Config: config(`
  enabled                 = false
  hard_stop_after         = "60s"
  peers_port1             = 1024
  tuning_buffer_size      = 16384
  tuning_spread_checks    = 2
  tuning_ssl_bind_options = ["prefer-client-ciphers"]
  defaults_timeout_client = "30s"
  defaults_retries        = 3
  defaults_redispatch     = "-1"
  defaults_init_addr      = ["last", "libc"]
  logging_facility        = "local0"
  logging_level           = "info"
  stats_users             = []
  stats_prometheus_bind   = ["*:8404"]
  cache_max_age           = 60`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "stats_users.#", "0"),
					testAccCheckHAProxyDataSource(typ+".test"),
					testAccCheckHAProxyConfig(false, `^ hard-stop-after 60s$`, `^ option redispatch -1$`, `^ default-server init-addr last,libc$`, ` local0 info$`),
				),
			},
		},
	})
}

func TestAccHAProxySettingsResource_CreateBlocked(t *testing.T) {
	haproxyPreCheck(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `resource "opnsense_haproxy_settings" "test" {}`,
			ExpectError: regexp.MustCompile("Import Required"),
		}},
	})
}
