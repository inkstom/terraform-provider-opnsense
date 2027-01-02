package haproxy_test

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccCheckHAProxyDataSource pairs every attribute in the state of
// data.<addr> with the resource at addr. Set and list elements are covered
// too, since they are flattened into the state's attributes.
func testAccCheckHAProxyDataSource(addr string, skipPrefixes ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		d := "data." + addr
		ds, ok := s.RootModule().Resources[d]
		if !ok {
			return fmt.Errorf("%s not found in state", d)
		}
		// Guards against a data source that reads back almost nothing.
		if len(ds.Primary.Attributes) < 4 {
			return fmt.Errorf("%s has only %d attributes in state", d, len(ds.Primary.Attributes))
		}
		var checks []resource.TestCheckFunc
		for k := range ds.Primary.Attributes {
			if k != "%" && !slices.ContainsFunc(skipPrefixes, func(p string) bool { return strings.HasPrefix(k, p) }) {
				checks = append(checks, resource.TestCheckResourceAttrPair(d, k, addr, k))
			}
		}
		return resource.ComposeAggregateTestCheckFunc(checks...)(s)
	}
}

// TestAccHAProxyDataSources reads each resource of a minimal chain back
// through its data source.
func TestAccHAProxyDataSources(t *testing.T) {
	haproxyPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "opnsense_haproxy_server" "test" {
  name    = "tfacc-ds-server"
  address = "192.0.2.30"
}

resource "opnsense_haproxy_backend" "test" {
  name           = "tfacc-ds-backend"
  linked_servers = [opnsense_haproxy_server.test.id]
}

resource "opnsense_haproxy_condition" "test" {
  name       = "tfacc-ds-condition"
  expression = "path_beg"
  value      = "/tfacc/"
}

resource "opnsense_haproxy_rule" "test" {
  name          = "tfacc-ds-rule"
  condition_ids = [opnsense_haproxy_condition.test.id]
  type          = "use_backend"
  use_backend   = opnsense_haproxy_backend.test.id
}

resource "opnsense_haproxy_frontend" "test" {
  name            = "tfacc-ds-frontend"
  bind            = ["127.0.0.1:18090"]
  default_backend = opnsense_haproxy_backend.test.id
}

data "opnsense_haproxy_server" "test" {
  id = opnsense_haproxy_server.test.id
}

data "opnsense_haproxy_backend" "test" {
  id = opnsense_haproxy_backend.test.id
}

data "opnsense_haproxy_condition" "test" {
  id = opnsense_haproxy_condition.test.id
}

data "opnsense_haproxy_rule" "test" {
  id = opnsense_haproxy_rule.test.id
}

data "opnsense_haproxy_frontend" "test" {
  id = opnsense_haproxy_frontend.test.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckHAProxyDataSource("opnsense_haproxy_server.test"),
					testAccCheckHAProxyDataSource("opnsense_haproxy_backend.test"),
					testAccCheckHAProxyDataSource("opnsense_haproxy_condition.test"),
					testAccCheckHAProxyDataSource("opnsense_haproxy_rule.test"),
					testAccCheckHAProxyDataSource("opnsense_haproxy_frontend.test"),
				),
			},
		},
	})
}

func TestAccHAProxyDataSources_NotFound(t *testing.T) {
	haproxyPreCheck(t)

	for _, typ := range []string{
		"opnsense_haproxy_server",
		"opnsense_haproxy_backend",
		"opnsense_haproxy_condition",
		"opnsense_haproxy_rule",
		"opnsense_haproxy_frontend",
		"opnsense_haproxy_user",
		"opnsense_haproxy_group",
		"opnsense_haproxy_health_check",
		"opnsense_haproxy_error_file",
		"opnsense_haproxy_lua_script",
		"opnsense_haproxy_map_file",
		"opnsense_haproxy_cpu_affinity",
		"opnsense_haproxy_fastcgi_application",
		"opnsense_haproxy_resolver",
		"opnsense_haproxy_mailer",
	} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config:      `data "` + typ + `" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
						ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
					},
				},
			})
		})
	}
}

// withDataSource builds a resource of type typ with body and its data source.
func withDataSource(typ, body string) string {
	return fmt.Sprintf(`
resource %[1]q "test" {
%[2]s
}

data %[1]q "test" {
  id = %[1]s.test.id
}
`, typ, body)
}
