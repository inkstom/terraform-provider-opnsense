package proxy_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The PAC file is served by the web GUI, not the API, so the check is
// read-back plus a successful reconfigure.
func TestAccWebProxyPacMatchResource(t *testing.T) {
	proxyPreCheck(t)
	const typ = "opnsense_web_proxy_pac_match"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: objectConfig(typ, `name              = "tfacc-match"
  description       = "tfacc match"
  negate            = true
  match_type        = "date_range"
  hostname          = "*.example.com"
  url               = "example.com/index*"
  network           = "192.0.2.0/24"
  domain_level_from = 1
  domain_level_to   = 3
  time_from         = 8
  time_to           = 17
  date_from         = "MAR"
  date_to           = "OCT"
  weekday_from      = "TUE"
  weekday_to        = "FRI"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "name", "tfacc-match"),
					resource.TestCheckResourceAttr(typ+".test", "description", "tfacc match"),
					resource.TestCheckResourceAttr(typ+".test", "negate", "true"),
					resource.TestCheckResourceAttr(typ+".test", "match_type", "date_range"),
					resource.TestCheckResourceAttr(typ+".test", "hostname", "*.example.com"),
					resource.TestCheckResourceAttr(typ+".test", "url", "example.com/index*"),
					resource.TestCheckResourceAttr(typ+".test", "network", "192.0.2.0/24"),
					resource.TestCheckResourceAttr(typ+".test", "domain_level_from", "1"),
					resource.TestCheckResourceAttr(typ+".test", "domain_level_to", "3"),
					resource.TestCheckResourceAttr(typ+".test", "time_from", "8"),
					resource.TestCheckResourceAttr(typ+".test", "time_to", "17"),
					resource.TestCheckResourceAttr(typ+".test", "date_from", "MAR"),
					resource.TestCheckResourceAttr(typ+".test", "date_to", "OCT"),
					resource.TestCheckResourceAttr(typ+".test", "weekday_from", "TUE"),
					resource.TestCheckResourceAttr(typ+".test", "weekday_to", "FRI"),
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
				Config: objectConfig(typ, `name       = "tfacc-match-2"
  match_type = "plain_hostname"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "negate", "false"),
					resource.TestCheckResourceAttr(typ+".test", "match_type", "plain_hostname"),
					resource.TestCheckResourceAttr(typ+".test", "hostname", ""),
					resource.TestCheckResourceAttr(typ+".test", "domain_level_from", "-1"),
					resource.TestCheckResourceAttr(typ+".test", "time_to", "-1"),
					resource.TestCheckResourceAttr(typ+".test", "date_from", "JAN"),
					resource.TestCheckResourceAttr(typ+".test", "date_to", "DEC"),
					resource.TestCheckResourceAttr(typ+".test", "weekday_from", "MON"),
					resource.TestCheckResourceAttr(typ+".test", "weekday_to", "SUN"),
					acctest.DataSourcePairs(typ),
				),
			},
		},
	})
}

func TestAccWebProxyPacMatchDataSource_NotFound(t *testing.T) {
	proxyPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps:                    []resource.TestStep{notFoundStep("opnsense_web_proxy_pac_match")},
	})
}
