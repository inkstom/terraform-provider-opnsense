package proxy_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The PAC file is served by the web GUI, not the API, so the check is
// read-back plus a successful reconfigure.
func TestAccWebProxyPacProxyResource(t *testing.T) {
	proxyPreCheck(t)
	const typ = "opnsense_web_proxy_pac_proxy"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: objectConfig(typ, `name        = "tfacc-proxy"
  proxy_type  = "PROXY"
  url         = "192.0.2.10:3128"
  description = "tfacc proxy"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "name", "tfacc-proxy"),
					resource.TestCheckResourceAttr(typ+".test", "proxy_type", "PROXY"),
					resource.TestCheckResourceAttr(typ+".test", "url", "192.0.2.10:3128"),
					resource.TestCheckResourceAttr(typ+".test", "description", "tfacc proxy"),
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
				Config: objectConfig(typ, `name       = "tfacc-direct"
  proxy_type = "DIRECT"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "name", "tfacc-direct"),
					resource.TestCheckResourceAttr(typ+".test", "proxy_type", "DIRECT"),
					resource.TestCheckResourceAttr(typ+".test", "url", ""),
					resource.TestCheckResourceAttr(typ+".test", "description", ""),
					acctest.DataSourcePairs(typ),
				),
			},
		},
	})
}

func TestAccWebProxyPacProxyDataSource_NotFound(t *testing.T) {
	proxyPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps:                    []resource.TestStep{notFoundStep("opnsense_web_proxy_pac_proxy")},
	})
}
