package dnscryptproxy_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// dnscrypt-proxy stays disabled, so the check is read-back plus a successful
// reconfigure; the plugin offers no API view of the rendered rules.
func TestAccDnscryptProxyServerResource(t *testing.T) {
	dnscryptPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: objectConfig("opnsense_dnscrypt_proxy_server", `enabled = false
  name    = "tfacc"
  stamp   = "AQcAAAAAAAAADTE5Mi4wLjIuMTo4NDQz"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_server.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_server.test", "name", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_server.test", "stamp", "AQcAAAAAAAAADTE5Mi4wLjIuMTo4NDQz"),
					acctest.DataSourcePairs("opnsense_dnscrypt_proxy_server"),
				),
			},
			{
				ResourceName:      "opnsense_dnscrypt_proxy_server.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Every optional attribute omitted: defaults must read back without a diff.
			{
				Config: objectConfig("opnsense_dnscrypt_proxy_server", `name  = "tfacc-2"
  stamp = "AQcAAAAAAAAAEjE5OC41MS4xMDAuMTo4NDQz"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_server.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_server.test", "name", "tfacc-2"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_server.test", "stamp", "AQcAAAAAAAAAEjE5OC41MS4xMDAuMTo4NDQz"),
					acctest.DataSourcePairs("opnsense_dnscrypt_proxy_server"),
				),
			},
		},
	})
}

func TestAccDnscryptProxyServerDataSource_NotFound(t *testing.T) {
	dnscryptPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_dnscrypt_proxy_server" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}
