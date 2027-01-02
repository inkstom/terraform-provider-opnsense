package postfix_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The first apply sets every attribute with postfix disabled. The second
// starts postfix on 127.0.0.1:2525 only (no smart host, relaying limited to
// loopback) and checks the service status; attributes it omits keep the
// first step's values. CheckDestroy restores the settings saved before the
// test, which switches postfix off again.
func TestAccPostfixSettingsResource(t *testing.T) {
	postfixPreCheck(t)
	restore := acctest.SnapshotSettings(t, "postfix/general/get", "postfix/general/set", "postfix/service/reconfigure")

	const typ = "opnsense_postfix_settings"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccCheckPostfixStatus("disabled")),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_postfix_settings" "test" {}`,
				ResourceName:       typ + ".test",
				ImportState:        true,
				ImportStateId:      "postfix_settings",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_postfix_settings" "test" {
  enabled                         = false
  hostname                        = "mail.tfacc.example.com"
  domain                          = "tfacc.example.com"
  origin                          = "tfacc.example.com"
  listen_addresses                = ["127.0.0.1", "::1"]
  listen_port                     = 2525
  ip_version                      = "ipv4"
  bind_address                    = "192.0.2.25"
  bind_address6                   = "2001:db8::25"
  trusted_networks                = ["127.0.0.0/8", "192.0.2.0/24"]
  banner                          = "tfacc ESMTP"
  message_size_limit              = 1024000
  masquerade_domains              = ["tfacc.example.com"]
  tls_server_compatibility        = "modern"
  tls_client_compatibility        = "old"
  tls_wrapper_mode                = true
  certificate                     = ""
  ca                              = ""
  smtp_client_security            = "encrypt"
  smart_host                      = ""
  smtp_auth_enabled               = true
  smtp_auth_username              = "tfacc"
  smtp_auth_password              = "tfacc-secret"
  enforce_recipient_check         = true
  advanced_helo_restrictions      = true
  advanced_sender_restrictions    = true
  reject_unknown_client_hostname  = true
  reject_non_fqdn_helo_hostname   = true
  reject_invalid_helo_hostname    = true
  reject_unknown_helo_hostname    = true
  reject_unauth_pipelining        = false
  reject_unknown_sender_domain    = false
  reject_unknown_recipient_domain = false
  reject_non_fqdn_sender          = false
  reject_non_fqdn_recipient       = false
  permit_sasl_authenticated       = false
  permit_tls_client_certs         = false
  permit_trusted_networks         = false
  reject_unauth_destination       = true
  reject_unverified_recipient     = true
  delay_warning_time              = 4
}

data "opnsense_postfix_settings" "test" {
  depends_on = [opnsense_postfix_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "hostname", "mail.tfacc.example.com"),
					resource.TestCheckResourceAttr(typ+".test", "listen_port", "2525"),
					resource.TestCheckResourceAttr(typ+".test", "listen_addresses.#", "2"),
					resource.TestCheckTypeSetElemAttr(typ+".test", "listen_addresses.*", "::1"),
					resource.TestCheckResourceAttr(typ+".test", "ip_version", "ipv4"),
					resource.TestCheckResourceAttr(typ+".test", "bind_address6", "2001:db8::25"),
					resource.TestCheckResourceAttr(typ+".test", "trusted_networks.#", "2"),
					resource.TestCheckTypeSetElemAttr(typ+".test", "trusted_networks.*", "192.0.2.0/24"),
					resource.TestCheckResourceAttr(typ+".test", "message_size_limit", "1024000"),
					resource.TestCheckTypeSetElemAttr(typ+".test", "masquerade_domains.*", "tfacc.example.com"),
					resource.TestCheckResourceAttr(typ+".test", "tls_server_compatibility", "modern"),
					resource.TestCheckResourceAttr(typ+".test", "tls_wrapper_mode", "true"),
					resource.TestCheckResourceAttr(typ+".test", "smtp_client_security", "encrypt"),
					resource.TestCheckResourceAttr(typ+".test", "smtp_auth_password", "tfacc-secret"),
					resource.TestCheckResourceAttr(typ+".test", "advanced_sender_restrictions", "true"),
					resource.TestCheckResourceAttr(typ+".test", "reject_unknown_helo_hostname", "true"),
					resource.TestCheckResourceAttr(typ+".test", "reject_unauth_pipelining", "false"),
					resource.TestCheckResourceAttr(typ+".test", "permit_trusted_networks", "false"),
					resource.TestCheckResourceAttr(typ+".test", "delay_warning_time", "4"),
					acctest.DataSourcePairs(typ),
					testAccCheckPostfixStatus("disabled"),
				),
			},
			{
				Config: `
resource "opnsense_postfix_settings" "test" {
  enabled                      = true
  listen_addresses             = ["127.0.0.1"]
  listen_port                  = 2525
  bind_address                 = ""
  bind_address6                = ""
  trusted_networks             = ["127.0.0.0/8"]
  masquerade_domains           = []
  tls_wrapper_mode             = false
  smtp_client_security         = "may"
  smtp_auth_enabled            = false
  smtp_auth_username           = ""
  smtp_auth_password           = ""
  advanced_helo_restrictions   = false
  advanced_sender_restrictions = false
  permit_trusted_networks      = true
  delay_warning_time           = 0
}

data "opnsense_postfix_settings" "test" {
  depends_on = [opnsense_postfix_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "true"),
					resource.TestCheckResourceAttr(typ+".test", "trusted_networks.#", "1"),
					resource.TestCheckResourceAttr(typ+".test", "masquerade_domains.#", "0"),
					resource.TestCheckResourceAttr(typ+".test", "smtp_auth_password", ""),
					resource.TestCheckResourceAttr(typ+".test", "delay_warning_time", "0"),
					// Omitted attributes keep the previous step's values.
					resource.TestCheckResourceAttr(typ+".test", "hostname", "mail.tfacc.example.com"),
					resource.TestCheckResourceAttr(typ+".test", "tls_server_compatibility", "modern"),
					resource.TestCheckResourceAttr(typ+".test", "reject_unverified_recipient", "true"),
					acctest.DataSourcePairs(typ),
					testAccCheckPostfixStatus("running"),
				),
			},
		},
	})
}

func TestAccPostfixSettingsResource_CreateBlocked(t *testing.T) {
	postfixPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_postfix_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
