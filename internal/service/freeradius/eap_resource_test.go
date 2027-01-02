package freeradius_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The last step puts the plugin defaults the test VM has back. Certificate
// and CRL references stay unset: their refids differ per box.
func TestAccFreeradiusEapResource(t *testing.T) {
	freeradiusPreCheck(t)
	restore := acctest.SnapshotSettings(t, "freeradius/eap/get", "freeradius/eap/set", "freeradius/service/reconfigure")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableFreeradius),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_freeradius_eap" "test" {}`,
				ResourceName:       "opnsense_freeradius_eap.test",
				ImportState:        true,
				ImportStateId:      "freeradius_eap",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_freeradius_eap" "test" {
  default_eap_type      = "peap"
  elliptic_curve        = "secp384r1"
  pwd_enabled           = true
  pwd_server_id         = "tfacc@example.com"
  check_tls_common_name = true
  tls_min_version       = "1.2"
  tls_max_version       = "1.2"
}

data "opnsense_freeradius_eap" "test" {
  depends_on = [opnsense_freeradius_eap.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_freeradius_eap.test", "default_eap_type", "peap"),
					resource.TestCheckResourceAttr("opnsense_freeradius_eap.test", "elliptic_curve", "secp384r1"),
					resource.TestCheckResourceAttr("opnsense_freeradius_eap.test", "pwd_enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_freeradius_eap.test", "pwd_server_id", "tfacc@example.com"),
					resource.TestCheckResourceAttr("opnsense_freeradius_eap.test", "tls_min_version", "1.2"),
					resource.TestCheckResourceAttr("opnsense_freeradius_eap.test", "ca_certificates.#", "0"),
					acctest.DataSourcePairs("opnsense_freeradius_eap"),
				),
			},
			{
				Config: `
resource "opnsense_freeradius_eap" "test" {
  default_eap_type      = "md5"
  elliptic_curve        = "prime256v1"
  own_certificates      = false
  ca_certificates       = []
  certificate           = ""
  pwd_enabled           = false
  pwd_server_id         = "theserver@example.com"
  crl                   = ""
  check_tls_common_name = false
  tls_min_version       = "1.0"
  tls_max_version       = "1.3"
}

data "opnsense_freeradius_eap" "test" {
  depends_on = [opnsense_freeradius_eap.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_freeradius_eap.test", "default_eap_type", "md5"),
					resource.TestCheckResourceAttr("opnsense_freeradius_eap.test", "tls_max_version", "1.3"),
					acctest.DataSourcePairs("opnsense_freeradius_eap"),
				),
			},
		},
	})
}

// TestAccFreeradiusNewFields covers the os-freeradius 1.10.3 fields
// (OPNsense 26.7): older plugins ignore them and read them back empty.
func TestAccFreeradiusNewFields(t *testing.T) {
	newFieldsPreCheck(t)
	restore := acctest.SnapshotSettings(t, "freeradius/general/get", "freeradius/general/set", "freeradius/service/reconfigure")

	config := func(all bool, ttls string) string {
		return `
resource "opnsense_freeradius_settings" "test" {
  fallback_vlan_all_requests = ` + map[bool]string{true: "true", false: "false"}[all] + `
}

resource "opnsense_freeradius_eap" "test" {
  default_eap_ttls_type = "` + ttls + `"
}
`
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableFreeradius),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_freeradius_settings" "test" {}`,
				ResourceName:       "opnsense_freeradius_settings.test",
				ImportState:        true,
				ImportStateId:      "freeradius_settings",
				ImportStatePersist: true,
			},
			{
				Config:             `resource "opnsense_freeradius_settings" "test" {}` + "\n" + `resource "opnsense_freeradius_eap" "test" {}`,
				ResourceName:       "opnsense_freeradius_eap.test",
				ImportState:        true,
				ImportStateId:      "freeradius_eap",
				ImportStatePersist: true,
			},
			{
				Config: config(true, "gtc"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_freeradius_settings.test", "fallback_vlan_all_requests", "true"),
					resource.TestCheckResourceAttr("opnsense_freeradius_eap.test", "default_eap_ttls_type", "gtc"),
				),
			},
			{
				Config: config(false, "md5"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_freeradius_settings.test", "fallback_vlan_all_requests", "false"),
					resource.TestCheckResourceAttr("opnsense_freeradius_eap.test", "default_eap_ttls_type", "md5"),
				),
			},
		},
	})
}
