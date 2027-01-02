package dnscryptproxy_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Applying the blocklist settings runs the plugin's download script, as the
// GUI does. dnscrypt-proxy itself stays disabled. The last step puts the
// test VM's defaults (disabled, no lists) back.
func TestAccDnscryptProxyDnsblResource(t *testing.T) {
	dnscryptPreCheck(t)
	restore := acctest.SnapshotSettings(t, "dnscryptproxy/dnsbl/get", "dnscryptproxy/dnsbl/set", "dnscryptproxy/service/reconfigure")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             restore,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_dnscrypt_proxy_dnsbl" "test" {}`,
				ResourceName:       "opnsense_dnscrypt_proxy_dnsbl.test",
				ImportState:        true,
				ImportStateId:      "dnscrypt_proxy_dnsbl",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_dnscrypt_proxy_dnsbl" "test" {
  enabled = true
  lists   = ["aa", "yy"]
}

data "opnsense_dnscrypt_proxy_dnsbl" "test" {
  depends_on = [opnsense_dnscrypt_proxy_dnsbl.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_dnsbl.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_dnsbl.test", "lists.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_dnscrypt_proxy_dnsbl.test", "lists.*", "aa"),
					resource.TestCheckTypeSetElemAttr("opnsense_dnscrypt_proxy_dnsbl.test", "lists.*", "yy"),
					acctest.DataSourcePairs("opnsense_dnscrypt_proxy_dnsbl"),
				),
			},
			{
				Config: `
resource "opnsense_dnscrypt_proxy_dnsbl" "test" {
  enabled = false
  lists   = []
}

data "opnsense_dnscrypt_proxy_dnsbl" "test" {
  depends_on = [opnsense_dnscrypt_proxy_dnsbl.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_dnsbl.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_dnscrypt_proxy_dnsbl.test", "lists.#", "0"),
					acctest.DataSourcePairs("opnsense_dnscrypt_proxy_dnsbl"),
				),
			},
		},
	})
}

func TestAccDnscryptProxyDnsblResource_CreateBlocked(t *testing.T) {
	dnscryptPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_dnscrypt_proxy_dnsbl" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
