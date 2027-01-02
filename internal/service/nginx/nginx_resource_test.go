package nginx_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

var reverseProxyTypes = []string{
	"opnsense_nginx_syslog_target", "opnsense_nginx_upstream_server", "opnsense_nginx_upstream",
	"opnsense_nginx_location", "opnsense_nginx_http_server",
}

// testAccReverseProxyConfig is a minimal reverse proxy: every optional
// attribute omitted, nginx enabled on 127.0.0.1:18080 only.
const testAccReverseProxyConfig = `
resource "opnsense_nginx_settings" "test" {
  enabled = true
}

resource "opnsense_nginx_syslog_target" "test" {
  description = "tfacc-nginx"
  host        = "192.0.2.50"
}

resource "opnsense_nginx_upstream_server" "test" {
  description = "tfacc-nginx"
  server      = "192.0.2.10"
  port        = 8080
  priority    = 1
}

resource "opnsense_nginx_upstream" "test" {
  description = "tfacc-nginx"
  servers     = [opnsense_nginx_upstream_server.test.id]
}

resource "opnsense_nginx_location" "test" {
  description = "tfacc-nginx"
  url_pattern = "/"
  upstream    = opnsense_nginx_upstream.test.id
}

resource "opnsense_nginx_http_server" "test" {
  server_names          = ["tfacc.example.com"]
  listen_http_addresses = ["127.0.0.1:18080"]
  locations             = [opnsense_nginx_location.test.id]

  depends_on = [opnsense_nginx_settings.test]
}
`

// testAccReverseProxyConfigUpdated sets optional attributes on every type and
// adds a backup server.
const testAccReverseProxyConfigUpdated = `
resource "opnsense_nginx_settings" "test" {
  enabled = true
}

resource "opnsense_nginx_syslog_target" "test" {
  description = "tfacc-nginx-2"
  host        = "192.0.2.51"
  port        = 5514
  facility    = "local3"
  severity    = "warn"
  tag         = "tfacc"
  hostname    = false
}

resource "opnsense_nginx_upstream_server" "test" {
  description  = "tfacc-nginx-2"
  server       = "192.0.2.10"
  port         = 8081
  priority     = 5
  max_conns    = 100
  max_fails    = 3
  fail_timeout = 30
}

resource "opnsense_nginx_upstream_server" "backup" {
  description = "tfacc-nginx-backup"
  server      = "192.0.2.11"
  port        = 8081
  priority    = 1
  mode        = "backup"
}

resource "opnsense_nginx_upstream" "test" {
  description        = "tfacc-nginx-2"
  servers            = [opnsense_nginx_upstream_server.test.id, opnsense_nginx_upstream_server.backup.id]
  keepalive          = 16
  keepalive_timeout  = 30
  tls_enabled        = true
  tls_verify         = false
  tls_name_override  = "backend.tfacc.example.com"
  tls_protocol_versions = ["TLSv1.2", "TLSv1.3"]
}

resource "opnsense_nginx_location" "test" {
  description        = "tfacc-nginx-2"
  url_pattern        = "/app/"
  match_type         = "^~"
  upstream           = opnsense_nginx_upstream.test.id
  upstream_keepalive = true
  proxy_read_timeout = 60
  max_body_size      = "20m"
  cache_use_stale    = ["error", "timeout"]
}

resource "opnsense_nginx_http_server" "test" {
  server_names          = ["tfacc.example.com", "www.tfacc.example.com"]
  listen_http_addresses = ["127.0.0.1:18080", "127.0.0.1:18081"]
  locations             = [opnsense_nginx_location.test.id]
  syslog_targets        = [opnsense_nginx_syslog_target.test.id]
  access_log_format     = "main_ext"
  gzip                  = false
  bot_protection        = false
  trusted_proxies       = ["192.0.2.0/24"]
  real_ip_source        = "X-Forwarded-For"

  depends_on = [opnsense_nginx_settings.test]
}
`

func TestAccNginxReverseProxy(t *testing.T) {
	nginxPreCheck(t)
	restore := acctest.SnapshotSettings(t, "nginx/settings/get", "nginx/settings/set", "nginx/service/reconfigure")

	var dsPairs []resource.TestCheckFunc
	for _, typ := range reverseProxyTypes {
		dsPairs = append(dsPairs, acctest.DataSourcePairs(typ))
	}
	var imports []resource.TestStep
	for _, typ := range reverseProxyTypes {
		imports = append(imports, resource.TestStep{ResourceName: typ + ".test", ImportState: true, ImportStateVerify: true})
	}

	steps := []resource.TestStep{
		{
			Config:             `resource "opnsense_nginx_settings" "test" {}`,
			ResourceName:       "opnsense_nginx_settings.test",
			ImportState:        true,
			ImportStateId:      "nginx_settings",
			ImportStatePersist: true,
		},
		{
			Config: testAccReverseProxyConfig + dataSources(reverseProxyTypes...),
			Check: resource.ComposeAggregateTestCheckFunc(append(dsPairs,
				// Defaults with every optional attribute omitted.
				resource.TestCheckResourceAttr("opnsense_nginx_syslog_target.test", "facility", "local7"),
				resource.TestCheckResourceAttr("opnsense_nginx_syslog_target.test", "hostname", "true"),
				resource.TestCheckNoResourceAttr("opnsense_nginx_syslog_target.test", "port"),
				resource.TestCheckResourceAttr("opnsense_nginx_upstream_server.test", "mode", ""),
				resource.TestCheckNoResourceAttr("opnsense_nginx_upstream_server.test", "max_fails"),
				resource.TestCheckResourceAttr("opnsense_nginx_upstream.test", "load_balancing", ""),
				resource.TestCheckResourceAttr("opnsense_nginx_upstream.test", "tls_verify", "true"),
				resource.TestCheckResourceAttr("opnsense_nginx_upstream.test", "tls_protocol_versions.#", "0"),
				resource.TestCheckResourceAttrPair("opnsense_nginx_upstream.test", "servers.0", "opnsense_nginx_upstream_server.test", "id"),
				resource.TestCheckResourceAttr("opnsense_nginx_location.test", "match_type", ""),
				resource.TestCheckResourceAttr("opnsense_nginx_location.test", "proxy_intercept_errors", "Inherit"),
				resource.TestCheckResourceAttr("opnsense_nginx_location.test", "cache_min_uses", "1"),
				resource.TestCheckResourceAttrPair("opnsense_nginx_location.test", "upstream", "opnsense_nginx_upstream.test", "id"),
				resource.TestCheckResourceAttr("opnsense_nginx_http_server.test", "verify_client", "off"),
				resource.TestCheckResourceAttr("opnsense_nginx_http_server.test", "tls_protocols.#", "2"),
				resource.TestCheckResourceAttr("opnsense_nginx_http_server.test", "gzip", "true"),
				resource.TestCheckResourceAttr("opnsense_nginx_http_server.test", "large_client_header_buffers_number", "4"),
				resource.TestCheckResourceAttrPair("opnsense_nginx_http_server.test", "locations.0", "opnsense_nginx_location.test", "id"),
				testAccCheckNginxConfig(
					"listen 127.0.0.1:18080;",
					"server_name tfacc.example.com;",
					"server 192.0.2.10:8080 weight=1;",
					"location / {",
				),
				testAccCheckNginxStatus("running"),
			)...),
		},
	}
	steps = append(steps, imports...)
	steps = append(steps, resource.TestStep{
		Config: testAccReverseProxyConfigUpdated + dataSources(reverseProxyTypes...),
		Check: resource.ComposeAggregateTestCheckFunc(append(dsPairs,
			resource.TestCheckResourceAttr("opnsense_nginx_upstream_server.backup", "mode", "backup"),
			resource.TestCheckResourceAttr("opnsense_nginx_upstream.test", "servers.#", "2"),
			resource.TestCheckResourceAttr("opnsense_nginx_location.test", "match_type", "^~"),
			resource.TestCheckResourceAttr("opnsense_nginx_http_server.test", "server_names.#", "2"),
			resource.TestCheckResourceAttr("opnsense_nginx_http_server.test", "gzip", "false"),
			resource.TestCheckResourceAttrPair("opnsense_nginx_http_server.test", "syslog_targets.0", "opnsense_nginx_syslog_target.test", "id"),
			testAccCheckNginxConfig(
				"listen 127.0.0.1:18081;",
				"server 192.0.2.10:8081 weight=5 max_conns=100 max_fails=3 fail_timeout=30;",
				"server 192.0.2.11:8081 weight=1 backup;",
				"keepalive 16;",
				"location ^~ /app/ {",
				"client_max_body_size 20m;",
				"proxy_read_timeout 60",
				"proxy_ssl_name backend.tfacc.example.com;",
				"access_log syslog:server=192.0.2.51:5514,facility=local3,tag=tfacc,severity=warn,nohostname main_ext;",
			),
			testAccCheckNginxStatus("running"),
		)...),
	})

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableNginx),
		Steps:                    steps,
	})
}

func TestAccNginxDataSources_NotFound(t *testing.T) {
	nginxPreCheck(t)
	testAccNotFound(t, reverseProxyTypes)
}
