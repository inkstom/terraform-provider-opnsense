package nginx_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

var objectTypes = []string{
	"opnsense_nginx_tls_fingerprint", "opnsense_nginx_limit_zone", "opnsense_nginx_cache_path",
	"opnsense_nginx_credential", "opnsense_nginx_user_list", "opnsense_nginx_error_page",
	"opnsense_nginx_security_header", "opnsense_nginx_stream_server",
}

// testAccObjectsConfig covers the supporting object types with every optional
// attribute omitted, wired into an HTTP server on 127.0.0.1:18082 and a
// stream server on 127.0.0.1:18443 so nginx renders them.
const testAccObjectsConfig = `
resource "opnsense_nginx_settings" "test" {
  enabled = true
}

resource "opnsense_nginx_tls_fingerprint" "test" {
  description = "tfacc-nginx"
  user_agent  = "tfacc-agent/1.0"
  ciphers     = "0x1301:0x1302"
}

resource "opnsense_nginx_limit_zone" "test" {
  description = "tfacc-nginx"
}

resource "opnsense_nginx_cache_path" "test" {
  path = "/tmp/tfacc-nginx-cache"
  size = 10
}

resource "opnsense_nginx_credential" "test" {
  username = "tfacc"
  password = "tfacc-secret"
}

resource "opnsense_nginx_user_list" "test" {
  name  = "tfacc-nginx"
  users = [opnsense_nginx_credential.test.id]
}

resource "opnsense_nginx_error_page" "test" {
  name         = "tfacc-nginx"
  status_codes = ["404"]
  page_content = "<h1>not found</h1>"
}

resource "opnsense_nginx_security_header" "test" {
  description = "tfacc-nginx"
}

resource "opnsense_nginx_upstream_server" "test" {
  description = "tfacc-nginx-objects"
  server      = "192.0.2.20"
  port        = 443
  priority    = 1
}

resource "opnsense_nginx_upstream" "test" {
  description = "tfacc-nginx-objects"
  servers     = [opnsense_nginx_upstream_server.test.id]
}

resource "opnsense_nginx_stream_server" "test" {
  listen_addresses = ["127.0.0.1:18443"]
  upstream         = opnsense_nginx_upstream.test.id

  depends_on = [opnsense_nginx_settings.test]
}

resource "opnsense_nginx_location" "test" {
  description          = "tfacc-nginx-objects"
  url_pattern          = "/"
  root                 = "/usr/local/www"
  basic_auth_realm     = "tfacc"
  basic_auth_user_list = opnsense_nginx_user_list.test.id
  cache_path           = opnsense_nginx_cache_path.test.id
}

resource "opnsense_nginx_http_server" "test" {
  server_names          = ["objects.tfacc.example.com"]
  listen_http_addresses = ["127.0.0.1:18082"]
  locations             = [opnsense_nginx_location.test.id]
  security_header       = opnsense_nginx_security_header.test.id
  error_pages           = [opnsense_nginx_error_page.test.id]

  depends_on = [opnsense_nginx_settings.test]
}
`

const testAccObjectsConfigUpdated = `
resource "opnsense_nginx_settings" "test" {
  enabled = true
}

resource "opnsense_nginx_tls_fingerprint" "test" {
  description = "tfacc-nginx-2"
  user_agent  = "tfacc-agent/2.0"
  ciphers     = "0x1301:0x1303"
  curves      = "0x001d:0x0017"
  trusted     = true
}

resource "opnsense_nginx_limit_zone" "test" {
  description = "tfacc-nginx-2"
  size        = 20
  rate        = 5
  rate_unit   = "r/m"
}

resource "opnsense_nginx_cache_path" "test" {
  path          = "/tmp/tfacc-nginx-cache"
  size          = 20
  max_size      = 1
  inactive      = 30
  use_temp_path = true
}

resource "opnsense_nginx_credential" "test" {
  username = "tfacc"
  password = "tfacc-secret-2"
}

resource "opnsense_nginx_credential" "second" {
  username = "tfacc2"
  password = "tfacc-secret-3"
}

resource "opnsense_nginx_user_list" "test" {
  name  = "tfacc-nginx-2"
  users = [opnsense_nginx_credential.test.id, opnsense_nginx_credential.second.id]
}

resource "opnsense_nginx_error_page" "test" {
  name         = "tfacc-nginx-2"
  status_codes = ["404", "403"]
  page_content = "<h1>tfacc</h1>"
  response     = "200"
}

resource "opnsense_nginx_security_header" "test" {
  description                    = "tfacc-nginx-2"
  referrer                       = "same-origin"
  content_type_options           = true
  strict_transport_security_time = 31536000
}

resource "opnsense_nginx_upstream_server" "test" {
  description = "tfacc-nginx-objects"
  server      = "192.0.2.20"
  port        = 443
  priority    = 1
}

resource "opnsense_nginx_upstream" "test" {
  description = "tfacc-nginx-objects"
  servers     = [opnsense_nginx_upstream_server.test.id]
}

resource "opnsense_nginx_stream_server" "test" {
  listen_addresses      = ["127.0.0.1:18443", "127.0.0.1:18444"]
  upstream              = opnsense_nginx_upstream.test.id
  proxy_connect_timeout = 5
  proxy_timeout         = 300
  access_log_format     = "anonymized"

  depends_on = [opnsense_nginx_settings.test]
}

resource "opnsense_nginx_location" "test" {
  description          = "tfacc-nginx-objects"
  url_pattern          = "/"
  root                 = "/usr/local/www"
  basic_auth_realm     = "tfacc"
  basic_auth_user_list = opnsense_nginx_user_list.test.id
  cache_path           = opnsense_nginx_cache_path.test.id
}

resource "opnsense_nginx_http_server" "test" {
  server_names          = ["objects.tfacc.example.com"]
  listen_http_addresses = ["127.0.0.1:18082"]
  locations             = [opnsense_nginx_location.test.id]
  security_header       = opnsense_nginx_security_header.test.id
  error_pages           = [opnsense_nginx_error_page.test.id]

  depends_on = [opnsense_nginx_settings.test]
}
`

func TestAccNginxObjects(t *testing.T) {
	nginxPreCheck(t)
	restore := acctest.SnapshotSettings(t, "nginx/settings/get", "nginx/settings/set", "nginx/service/reconfigure")

	var dsPairs []resource.TestCheckFunc
	for _, typ := range objectTypes {
		dsPairs = append(dsPairs, acctest.DataSourcePairs(typ))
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
			Config: testAccObjectsConfig + dataSources(objectTypes...),
			Check: resource.ComposeAggregateTestCheckFunc(append(dsPairs,
				resource.TestCheckResourceAttr("opnsense_nginx_tls_fingerprint.test", "trusted", "false"),
				resource.TestCheckResourceAttr("opnsense_nginx_limit_zone.test", "rate", "20"),
				resource.TestCheckResourceAttr("opnsense_nginx_limit_zone.test", "rate_unit", "r/s"),
				resource.TestCheckResourceAttr("opnsense_nginx_cache_path.test", "use_temp_path", "false"),
				resource.TestCheckResourceAttr("opnsense_nginx_credential.test", "password", "tfacc-secret"),
				resource.TestCheckResourceAttr("opnsense_nginx_error_page.test", "response", ""),
				resource.TestCheckResourceAttr("opnsense_nginx_security_header.test", "strict_transport_security_include_subdomains", "true"),
				resource.TestCheckResourceAttr("opnsense_nginx_stream_server.test", "route_field", "upstream"),
				resource.TestCheckResourceAttr("opnsense_nginx_stream_server.test", "error_log_level", "info"),
				testAccCheckNginxConfig(
					"limit_req_zone $binary_remote_addr zone=",
					":10m rate=20r/s;",
					"proxy_cache_path /tmp/tfacc-nginx-cache levels=1:2 keys_zone=",
					"use_temp_path=off;",
					"listen 127.0.0.1:18443;",
					"server 192.0.2.20:443 weight=1;",
					"listen 127.0.0.1:18082;",
					`auth_basic "tfacc";`,
					"error_page 404 /error_",
				),
				testAccCheckNginxStatus("running"),
			)...),
		},
	}
	for _, typ := range objectTypes {
		steps = append(steps, resource.TestStep{ResourceName: typ + ".test", ImportState: true, ImportStateVerify: true})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccObjectsConfigUpdated + dataSources(objectTypes...),
		Check: resource.ComposeAggregateTestCheckFunc(append(dsPairs,
			resource.TestCheckResourceAttr("opnsense_nginx_tls_fingerprint.test", "trusted", "true"),
			resource.TestCheckResourceAttr("opnsense_nginx_credential.test", "password", "tfacc-secret-2"),
			resource.TestCheckResourceAttr("opnsense_nginx_user_list.test", "users.#", "2"),
			resource.TestCheckResourceAttr("opnsense_nginx_error_page.test", "page_content", "<h1>tfacc</h1>"),
			resource.TestCheckResourceAttr("opnsense_nginx_security_header.test", "referrer", "same-origin"),
			testAccCheckNginxConfig(
				":20m rate=5r/m;",
				"max_size=1g inactive=30m use_temp_path=on;",
				"listen 127.0.0.1:18444;",
				"proxy_connect_timeout 5",
				"error_page 403 404 =200 /error_",
				"Referrer-Policy",
				"X-Content-Type-Options",
				"Strict-Transport-Security",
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

func TestAccNginxObjectDataSources_NotFound(t *testing.T) {
	nginxPreCheck(t)
	testAccNotFound(t, objectTypes)
}
