package haproxy_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccCheckHAProxyHealthCheckRendered points the backend at the health
// monitor through the API (opnsense_haproxy_backend has no health check
// attribute), checks the rendered backend, then unlinks it again so destroy
// can delete the monitor.
func testAccCheckHAProxyHealthCheckRendered(want ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		backend := s.RootModule().Resources["opnsense_haproxy_backend.hc"].Primary.ID
		hc := s.RootModule().Resources["opnsense_haproxy_health_check.test"].Primary.ID
		link := func(id string) error {
			var out struct {
				Result string `json:"result"`
			}
			body := map[string]any{"backend": map[string]string{"healthCheck": id}}
			if err := haproxyRawCall(http.MethodPost, "haproxy/settings/setBackend/"+backend, body, &out); err != nil {
				return err
			}
			if out.Result != "saved" {
				return fmt.Errorf("linking health monitor %q: result %q", id, out.Result)
			}
			return nil
		}
		if err := link(hc); err != nil {
			return err
		}
		err := testAccCheckHAProxyRendered(func(conf string, _ map[string]string) error {
			return haproxyConfContains(conf, want...)
		})(s)
		if uerr := link(""); uerr != nil && err == nil {
			err = uerr
		}
		return err
	}
}

func TestAccHAProxyHealthCheck(t *testing.T) {
	haproxyPreCheck(t)

	config := func(body string) string {
		return fmt.Sprintf(`
resource "opnsense_haproxy_server" "hc" {
  name    = "tfacc-hc-server"
  address = "192.0.2.40"
  port    = 80
}

resource "opnsense_haproxy_backend" "hc" {
  name           = "tfacc-hc-backend"
  linked_servers = [opnsense_haproxy_server.hc.id]
}

resource "opnsense_haproxy_health_check" "test" {
%s
}

data "opnsense_haproxy_health_check" "test" {
  id = opnsense_haproxy_health_check.test.id
}
`, body)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(`  name = "tfacc-hc"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_haproxy_health_check.test", "type", "http"),
					resource.TestCheckResourceAttr("opnsense_haproxy_health_check.test", "interval", "2s"),
					resource.TestCheckResourceAttr("opnsense_haproxy_health_check.test", "ssl", "nopref"),
					resource.TestCheckResourceAttr("opnsense_haproxy_health_check.test", "check_port", "-1"),
					resource.TestCheckResourceAttr("opnsense_haproxy_health_check.test", "http_method", "options"),
					resource.TestCheckResourceAttr("opnsense_haproxy_health_check.test", "http_expression", ""),
					resource.TestCheckResourceAttr("opnsense_haproxy_health_check.test", "tcp_match_type", "string"),
					resource.TestCheckResourceAttr("opnsense_haproxy_health_check.test", "agent_port", "-1"),
					testAccCheckHAProxyDataSource("opnsense_haproxy_health_check.test"),
					testAccCheckHAProxyHealthCheckRendered(
						"# health check: tfacc-hc",
						"option httpchk",
						"http-check send meth OPTIONS uri / ver HTTP/1.0",
					),
				),
			},
			{ResourceName: "opnsense_haproxy_health_check.test", ImportState: true, ImportStateVerify: true},
			{
				Config: config(`
  name                    = "tfacc-hc"
  description             = "updated"
  interval                = "5s"
  ssl                     = "sslsni"
  ssl_sni                 = "app.example.com"
  check_port              = 8080
  http_method             = "get"
  http_uri                = "/healthz"
  http_version            = "http11"
  http_host               = "app.example.com"
  http_expression_enabled = true
  http_expression         = "status"
  http_value              = "503"
  tcp_enabled             = true
  tcp_send_value          = "PING"
  tcp_match_type          = "rstring"
  tcp_negate              = true
  tcp_match_value         = "^PONG"
  agent_port              = 9999
  mysql_user              = "tfacc"
  mysql_post41            = true
  pgsql_user              = "tfacc"
  smtp_domain             = "example.com"
  esmtp_domain            = "example.com"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_haproxy_health_check.test", "check_port", "8080"),
					resource.TestCheckResourceAttr("opnsense_haproxy_health_check.test", "tcp_negate", "true"),
					resource.TestCheckResourceAttr("opnsense_haproxy_health_check.test", "tcp_match_value", "^PONG"),
					testAccCheckHAProxyDataSource("opnsense_haproxy_health_check.test"),
					// http_negate stays false: os-haproxy renders it as "expect status ! 503", which haproxy -c rejects.
					testAccCheckHAProxyHealthCheckRendered(
						"http-check send meth GET uri /healthz ver HTTP/1.1 hdr Host app.example.com",
						"http-check expect status 503",
					),
				),
			},
		},
	})
}
