package dnscryptproxy_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// dnscrypt-proxy stays disabled, so the check is read-back plus a successful
// reconfigure; the plugin offers no API view of the rendered rules.
func TestAccDnscryptProxyOverrideResource(t *testing.T) {
	dnscryptPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: objectConfig("opnsense_dnscrypt_proxy_override", `enabled     = false
  name        = "www.tfacc.*"
  destination = "192.0.2.10"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_override.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_override.test", "name", "www.tfacc.*"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_override.test", "destination", "192.0.2.10"),
					acctest.DataSourcePairs("opnsense_dnscrypt_proxy_override"),
				),
			},
			{
				ResourceName:      "opnsense_dnscrypt_proxy_override.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Every optional attribute omitted: defaults must read back without a diff.
			{
				Config: objectConfig("opnsense_dnscrypt_proxy_override", `name        = "tfacc.example.com"
  destination = "target.example.com"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_override.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_override.test", "name", "tfacc.example.com"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_override.test", "destination", "target.example.com"),
					acctest.DataSourcePairs("opnsense_dnscrypt_proxy_override"),
				),
			},
		},
	})
}

func TestAccDnscryptProxyOverrideDataSource_NotFound(t *testing.T) {
	dnscryptPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_dnscrypt_proxy_override" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}
