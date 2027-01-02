package dnscryptproxy_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// dnscrypt-proxy stays disabled, so the check is read-back plus a successful
// reconfigure; the plugin offers no API view of the rendered rules.
func TestAccDnscryptProxyWhitelistResource(t *testing.T) {
	dnscryptPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: objectConfig("opnsense_dnscrypt_proxy_whitelist", `enabled     = false
  name        = "*.tfacc.example.com"
  description = "tf-acc"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_whitelist.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_whitelist.test", "name", "*.tfacc.example.com"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_whitelist.test", "description", "tf-acc"),
					acctest.DataSourcePairs("opnsense_dnscrypt_proxy_whitelist"),
				),
			},
			{
				ResourceName:      "opnsense_dnscrypt_proxy_whitelist.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Every optional attribute omitted: defaults must read back without a diff.
			{
				Config: objectConfig("opnsense_dnscrypt_proxy_whitelist", `name = "ads.tfacc.*"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_whitelist.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_whitelist.test", "name", "ads.tfacc.*"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_whitelist.test", "description", ""),
					acctest.DataSourcePairs("opnsense_dnscrypt_proxy_whitelist"),
				),
			},
		},
	})
}

func TestAccDnscryptProxyWhitelistDataSource_NotFound(t *testing.T) {
	dnscryptPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_dnscrypt_proxy_whitelist" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}
