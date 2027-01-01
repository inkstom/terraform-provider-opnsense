package ipsec_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// Charon values a fresh OPNsense has; the restore step sets them back.
const testAccIpsecCharonDefaults = `
  charon = {
    threads            = 16
    retransmit_tries   = -1
    retransmit_timeout = -1
  }
  syslog = {
    levels = { ike = 1 }
  }
  attr = {
    dns       = []
    pfs_group = -1
  }
  xauth_pam = {
    pam_service = "ipsec"
  }`

// The test VM has automatic VPN rules on, no passthrough networks and the
// default charon values; the restore step puts that back.
func TestAccIpsecSettingsResource(t *testing.T) {
	res := "opnsense_ipsec_settings.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_ipsec_settings" "test" {}`,
				ResourceName:       "opnsense_ipsec_settings.test",
				ImportState:        true,
				ImportStateId:      "ipsec_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccIpsecSettingsConfig(true, `["192.0.2.0/24", "198.51.100.0/24"]`, `
  charon = {
    threads            = 8
    retransmit_tries   = 3
    retransmit_timeout = 2.5
  }
  syslog = {
    levels = { ike = 2 }
  }
  attr = {
    dns       = ["192.0.2.53"]
    pfs_group = 14
  }
  xauth_pam = {
    pam_service = "tfacc-ipsec"
  }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "charon.threads", "8"),
					resource.TestCheckResourceAttr(res, "charon.retransmit_tries", "3"),
					resource.TestCheckResourceAttr(res, "charon.retransmit_timeout", "2.5"),
					resource.TestCheckResourceAttr(res, "syslog.levels.ike", "2"),
					resource.TestCheckResourceAttr(res, "attr.dns.#", "1"),
					resource.TestCheckResourceAttr(res, "attr.pfs_group", "14"),
					resource.TestCheckResourceAttr(res, "xauth_pam.pam_service", "tfacc-ipsec"),
					// Unset nested attributes keep the firewall's value.
					resource.TestCheckResourceAttr(res, "charon.ikesa_table_size", "32"),
					resource.TestCheckResourceAttr(res, "charon.retransmit_base", "-1"),
					resource.TestCheckResourceAttr(res, "syslog.ike_name", "true"),
					resource.TestCheckResourceAttr(res, "syslog.levels.cfg", "1"),
					resource.TestCheckResourceAttr(res, "eap_radius.servers.#", "0"),
					resource.TestCheckResourceAttr(res, "xauth_pam.trim_email", "true"),
					resource.TestCheckResourceAttr("opnsense_ipsec_settings.test", "disable_vpn_rules", "true"),
					resource.TestCheckResourceAttr("opnsense_ipsec_settings.test", "passthrough_networks.#", "2"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr("opnsense_ipsec_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("data.opnsense_ipsec_settings.test", "passthrough_networks.#", "2"),
				),
			},
			{
				// Dropping every nested block while changing something else keeps their values.
				Config: testAccIpsecSettingsConfig(false, `["192.0.2.0/24", "198.51.100.0/24"]`, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectKnownValue(res, tfjsonpath.New("charon").AtMapKey("threads"), knownvalue.Int64Exact(8)),
					plancheck.ExpectKnownValue(res, tfjsonpath.New("syslog").AtMapKey("levels").AtMapKey("ike"), knownvalue.Int64Exact(2)),
				}},
				Check: resource.TestCheckResourceAttr(res, "attr.pfs_group", "14"),
			},
			{
				Config: testAccIpsecSettingsConfig(false, `[]`, testAccIpsecCharonDefaults),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_ipsec_settings.test", "disable_vpn_rules", "false"),
					resource.TestCheckResourceAttr("opnsense_ipsec_settings.test", "passthrough_networks.#", "0"),
					resource.TestCheckResourceAttr(res, "charon.threads", "16"),
					resource.TestCheckResourceAttr(res, "charon.retransmit_timeout", "-1"),
					resource.TestCheckResourceAttr(res, "attr.pfs_group", "-1"),
				),
			},
		},
	})
}

func TestAccIpsecSettingsResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_ipsec_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccIpsecSettingsConfig(noRules bool, passthrough, extra string) string {
	return fmt.Sprintf(`
resource "opnsense_ipsec_settings" "test" {
  disable_vpn_rules    = %[1]t
  passthrough_networks = %[2]s%[3]s
}

data "opnsense_ipsec_settings" "test" {
  depends_on = [opnsense_ipsec_settings.test]
}
`, noRules, passthrough, extra)
}

// retry_initiate_interval is new in OPNsense 26.7 (default 30).
func TestAccIpsecSettingsResource_RetryInitiateInterval(t *testing.T) {
	res := "opnsense_ipsec_settings.test"
	config := func(v int) string {
		return fmt.Sprintf(`
resource "opnsense_ipsec_settings" "test" {
  charon = { retry_initiate_interval = %d }
}`, v)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t); acctest.MinVersionPreCheck(t, "26.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_ipsec_settings" "test" {}`,
				ResourceName:       res,
				ImportState:        true,
				ImportStateId:      "ipsec_settings",
				ImportStatePersist: true,
			},
			{Config: config(45), Check: resource.TestCheckResourceAttr(res, "charon.retry_initiate_interval", "45")},
			{Config: config(30), Check: resource.TestCheckResourceAttr(res, "charon.retry_initiate_interval", "30")},
		},
	})
}
