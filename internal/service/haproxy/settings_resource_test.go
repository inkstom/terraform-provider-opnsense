package haproxy_test

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// haproxySettingsSnapshot returns the general settings as a set body, with
// option maps flattened to their selected keys.
func haproxySettingsSnapshot(t *testing.T) map[string]any {
	t.Helper()
	var res map[string]any
	if err := haproxyRawCall(http.MethodGet, "haproxy/settings/get", nil, &res); err != nil {
		t.Fatalf("snapshot: %s", err)
	}
	var flatten func(v any) any
	flatten = func(v any) any {
		switch m := v.(type) {
		case map[string]any:
			isOptions, selected := len(m) > 0, []string{}
			for k, o := range m {
				om, ok := o.(map[string]any)
				if _, hasSel := om["selected"]; !ok || !hasSel {
					isOptions = false
					break
				}
				if s := fmt.Sprint(om["selected"]); s == "1" || s == "true" {
					selected = append(selected, k)
				}
			}
			if isOptions {
				return strings.Join(selected, ",")
			}
			out := map[string]any{}
			for k, o := range m {
				out[k] = flatten(o)
			}
			return out
		case []any:
			// Empty relation fields come back as [].
			return ""
		}
		return v
	}
	general := res["haproxy"].(map[string]any)["general"]
	return map[string]any{"haproxy": map[string]any{"general": flatten(general)}}
}

// The test never enables HAProxy: the rendered config is the live check. The
// last step puts the VM's defaults back, and CheckDestroy restores the
// snapshot taken before the test (with HAProxy disabled) even if a step fails.
func TestAccHAProxySettingsResource(t *testing.T) {
	haproxyPreCheck(t)
	snapshot := haproxySettingsSnapshot(t)
	snapshot["haproxy"].(map[string]any)["general"].(map[string]any)["enabled"] = "0"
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
		CheckDestroy: func(*terraform.State) error {
			var res map[string]any
			if err := haproxyRawCall(http.MethodPost, "haproxy/settings/set", snapshot, &res); err != nil || res["result"] != "saved" {
				return fmt.Errorf("restoring HAProxy settings: %v %v", res, err)
			}
			return haproxyRawCall(http.MethodPost, "haproxy/service/reconfigure", map[string]any{}, &res)
		},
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
