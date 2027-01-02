package unbound_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccUnboundDnsblDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.1") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `data "opnsense_unbound_dnsbl" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
			ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
		}},
	})
}

// dsCovPairs pairs id, attrs and every attribute in the data source's state
// (which covers set elements) with the resource.
func dsCovPairs(typ string, attrs ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		d := "data." + typ + ".test"
		ds, ok := s.RootModule().Resources[d]
		if !ok {
			return fmt.Errorf("%s not found in state", d)
		}
		keys := append([]string{"id"}, attrs...)
		for k := range ds.Primary.Attributes {
			if k != "%" {
				keys = append(keys, k)
			}
		}
		var checks []resource.TestCheckFunc
		for _, k := range keys {
			checks = append(checks, resource.TestCheckResourceAttrPair(d, k, typ+".test", k))
		}
		return resource.ComposeAggregateTestCheckFunc(checks...)(s)
	}
}

// opnsense_unbound_domain_override is left out: OPNsense 25.1 removed its API, so
// it can't be created on any version CI runs.
func TestAccUnboundDataSources(t *testing.T) {
	cases := []struct {
		typ    string
		config string
		attrs  []string
	}{
		{
			typ: "opnsense_unbound_host_override",
			config: `
resource "opnsense_unbound_host_override" "test" {
  hostname    = "tfacc-ds"
  domain      = "example.com"
  type        = "TXT"
  txt_data    = "v=tfaccds"
  add_ptr     = false
  ttl         = 300
  description = "tfacc data source"
}
`,
			attrs: []string{"enabled", "hostname", "domain", "type", "server", "mx_priority", "mx_host", "ttl", "txt_data", "add_ptr", "description"},
		},
		{
			typ: "opnsense_unbound_host_alias",
			config: testAccUnboundHostAliasBase() + `
resource "opnsense_unbound_host_alias" "test" {
  override    = opnsense_unbound_host_override.test.id
  hostname    = "tfacc-ds-alias"
  domain      = "example.com"
  description = "tfacc data source"
}
`,
			attrs: []string{"enabled", "override", "hostname", "domain", "description"},
		},
		{
			typ: "opnsense_unbound_forward",
			config: `
resource "opnsense_unbound_forward" "test" {
  enabled              = false
  domain               = "tfacc-ds.example.com"
  type                 = "dot"
  server_ip            = "192.0.2.53"
  server_port          = 853
  verify_cn            = "dns.example.com"
  forward_first        = true
  forward_tcp_upstream = true
  description          = "tfacc data source"
}
`,
			attrs: []string{"enabled", "domain", "type", "server_ip", "server_port", "verify_cn", "forward_first", "forward_tcp_upstream", "description"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { acctest.AccPreCheck(t) },
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config: tc.config + fmt.Sprintf(`
data %[1]q "test" {
  id = %[1]s.test.id
}
`, tc.typ),
					Check: dsCovPairs(tc.typ, tc.attrs...),
				}},
			})
		})
	}
}

func TestAccUnboundDataSources_NotFound(t *testing.T) {
	for _, typ := range []string{"opnsense_unbound_host_override", "opnsense_unbound_host_alias", "opnsense_unbound_forward"} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { acctest.AccPreCheck(t) },
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      fmt.Sprintf(`data %q "test" { id = "00000000-0000-0000-0000-000000000000" }`, typ),
					ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
				}},
			})
		})
	}
}
