package netsnmp_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has snmpd disabled with the plugin's defaults; the last step
// puts those back. The middle step starts snmpd on localhost only, with an
// SNMPv3 user, to prove the settings render into a configuration it accepts.
func TestAccSnmpSettingsResource(t *testing.T) {
	snmpPreCheck(t)
	restore := acctest.SnapshotSettings(t, "netsnmp/general/get", "netsnmp/general/set", "netsnmp/service/reconfigure")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableSnmp),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_snmp_settings" "test" {}`,
				ResourceName:       "opnsense_snmp_settings.test",
				ImportState:        true,
				ImportStateId:      "snmp_settings",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_snmp_settings" "test" {
  enabled           = true
  community         = "tfacccommunity"
  location          = "tf acc lab"
  contact           = "tf acc contact"
  layer3_visibility = true
  version_oid       = true
  agentx            = true
  observium         = true
  listen_addresses  = ["127.0.0.1"]
}

resource "opnsense_snmp_user" "test" {
  username       = "tfacc"
  password       = "tfaccpass1"
  encryption_key = "tfaccenc1"
}

data "opnsense_snmp_settings" "test" {
  depends_on = [opnsense_snmp_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_snmp_settings.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_snmp_settings.test", "community", "tfacccommunity"),
					resource.TestCheckResourceAttr("opnsense_snmp_settings.test", "location", "tf acc lab"),
					resource.TestCheckResourceAttr("opnsense_snmp_settings.test", "contact", "tf acc contact"),
					resource.TestCheckResourceAttr("opnsense_snmp_settings.test", "layer3_visibility", "true"),
					resource.TestCheckResourceAttr("opnsense_snmp_settings.test", "version_oid", "true"),
					resource.TestCheckResourceAttr("opnsense_snmp_settings.test", "agentx", "true"),
					resource.TestCheckResourceAttr("opnsense_snmp_settings.test", "observium", "true"),
					resource.TestCheckResourceAttr("opnsense_snmp_settings.test", "listen_addresses.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_snmp_settings.test", "listen_addresses.*", "127.0.0.1"),
					acctest.DataSourcePairs("opnsense_snmp_settings"),
					testAccCheckSnmpStatus("running"),
				),
			},
			{
				Config: `
resource "opnsense_snmp_settings" "test" {
  enabled           = false
  community         = ""
  location          = ""
  contact           = ""
  layer3_visibility = false
  version_oid       = false
  agentx            = false
  observium         = false
  listen_addresses  = []
}

data "opnsense_snmp_settings" "test" {
  depends_on = [opnsense_snmp_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_snmp_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_snmp_settings.test", "community", ""),
					resource.TestCheckResourceAttr("opnsense_snmp_settings.test", "listen_addresses.#", "0"),
					acctest.DataSourcePairs("opnsense_snmp_settings"),
					testAccCheckSnmpStatus("disabled"),
				),
			},
		},
	})
}

func TestAccSnmpSettingsResource_CreateBlocked(t *testing.T) {
	snmpPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_snmp_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
