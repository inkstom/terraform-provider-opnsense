package dnscryptproxy_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// dnscrypt-proxy stays disabled, so the check is read-back plus a successful
// reconfigure; the plugin offers no API view of the rendered rules.
func TestAccDnscryptProxyForwarderResource(t *testing.T) {
	dnscryptPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: objectConfig("opnsense_dnscrypt_proxy_forwarder", `enabled    = false
  domain     = "tfacc.example.com"
  dns_server = "192.0.2.53"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_forwarder.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_forwarder.test", "domain", "tfacc.example.com"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_forwarder.test", "dns_server", "192.0.2.53"),
					acctest.DataSourcePairs("opnsense_dnscrypt_proxy_forwarder"),
				),
			},
			{
				ResourceName:      "opnsense_dnscrypt_proxy_forwarder.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Every optional attribute omitted: defaults must read back without a diff.
			{
				Config: objectConfig("opnsense_dnscrypt_proxy_forwarder", `domain     = "tfacc-2.example.com"
  dns_server = "2001:db8::53"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_forwarder.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_forwarder.test", "domain", "tfacc-2.example.com"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_forwarder.test", "dns_server", "2001:db8::53"),
					acctest.DataSourcePairs("opnsense_dnscrypt_proxy_forwarder"),
				),
			},
		},
	})
}

func TestAccDnscryptProxyForwarderDataSource_NotFound(t *testing.T) {
	dnscryptPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_dnscrypt_proxy_forwarder" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}
