package proxy_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The list is only stored: fetching it needs internet access, so the check is
// read-back plus a successful reconfigure.
func TestAccWebProxyRemoteBlacklistResource(t *testing.T) {
	proxyPreCheck(t)
	const typ = "opnsense_web_proxy_remote_blacklist"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: objectConfig(typ, `enabled     = false
  filename    = "tfacc"
  url         = "https://192.0.2.1/blacklist.tar.gz"
  username    = "tfacc"
  password    = "tfacc pass"
  verify_ssl  = false
  description = "tfacc blacklist"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "false"),
					resource.TestCheckResourceAttr(typ+".test", "filename", "tfacc"),
					resource.TestCheckResourceAttr(typ+".test", "url", "https://192.0.2.1/blacklist.tar.gz"),
					resource.TestCheckResourceAttr(typ+".test", "username", "tfacc"),
					resource.TestCheckResourceAttr(typ+".test", "password", "tfacc pass"),
					resource.TestCheckResourceAttr(typ+".test", "verify_ssl", "false"),
					resource.TestCheckResourceAttr(typ+".test", "description", "tfacc blacklist"),
					acctest.DataSourcePairs(typ),
				),
			},
			{
				ResourceName:      typ + ".test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Every optional attribute omitted: defaults must read back without a diff.
			{
				Config: objectConfig(typ, `filename    = "tfacc2.txt"
  url         = "https://192.0.2.2/list.txt"
  description = "tfacc blacklist 2"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "true"),
					resource.TestCheckResourceAttr(typ+".test", "filename", "tfacc2.txt"),
					resource.TestCheckResourceAttr(typ+".test", "username", ""),
					resource.TestCheckResourceAttr(typ+".test", "password", ""),
					resource.TestCheckResourceAttr(typ+".test", "verify_ssl", "true"),
					acctest.DataSourcePairs(typ),
				),
			},
		},
	})
}

func TestAccWebProxyRemoteBlacklistDataSource_NotFound(t *testing.T) {
	proxyPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps:                    []resource.TestStep{notFoundStep("opnsense_web_proxy_remote_blacklist")},
	})
}
