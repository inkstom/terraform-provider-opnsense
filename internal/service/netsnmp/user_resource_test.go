package netsnmp_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSnmpUserResource(t *testing.T) {
	snmpPreCheck(t)

	config := func(body string) string {
		return `
resource "opnsense_snmp_user" "test" {
  ` + body + `
}

data "opnsense_snmp_user" "test" {
  id = opnsense_snmp_user.test.id
}
`
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(`
  enabled        = false
  username       = "tfacc"
  password       = "tfaccpass1"
  encryption_key = "tfaccenc1"
  write_access   = true`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_snmp_user.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_snmp_user.test", "username", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_snmp_user.test", "password", "tfaccpass1"),
					resource.TestCheckResourceAttr("opnsense_snmp_user.test", "encryption_key", "tfaccenc1"),
					resource.TestCheckResourceAttr("opnsense_snmp_user.test", "write_access", "true"),
					acctest.DataSourcePairs("opnsense_snmp_user"),
				),
			},
			{
				ResourceName:      "opnsense_snmp_user.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Every optional attribute omitted: defaults must read back without a diff.
			{
				Config: config(`
  username       = "tfacc-2"
  password       = "tfaccpass2"
  encryption_key = "tfaccenc2"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_snmp_user.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_snmp_user.test", "username", "tfacc-2"),
					resource.TestCheckResourceAttr("opnsense_snmp_user.test", "password", "tfaccpass2"),
					resource.TestCheckResourceAttr("opnsense_snmp_user.test", "write_access", "false"),
					acctest.DataSourcePairs("opnsense_snmp_user"),
				),
			},
		},
	})
}

func TestAccSnmpUserDataSource_NotFound(t *testing.T) {
	snmpPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_snmp_user" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}
