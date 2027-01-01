package ids_test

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

// The test VM has OPNsense's defaults with IDS disabled; the test never
// enables it, and the last step puts the defaults back.
func TestAccIDSSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_ids_settings" "test" {}`,
				ResourceName:       "opnsense_ids_settings.test",
				ImportState:        true,
				ImportStateId:      "ids_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccIDSSettingsConfig(`
  mode                = "divert"
  divert_listeners    = 2
  home_networks       = ["192.0.2.0/24", "198.51.100.0/24"]
  default_packet_size = 1514
  pattern_matcher     = "ac"
  syslog              = true
  syslog_verbosity    = "v"
  log_rotate          = "D0"
  log_save_count      = 10

  detect_profile             = "custom"
  detect_toclient_groups     = 5
  detect_toserver_groups     = 30
  eve_http_enabled           = true
  eve_http_extended          = true
  eve_http_dump_all_headers  = "both"
  eve_tls_enabled            = true
  eve_tls_session_resumption = true
  eve_tls_custom             = ["sni", "ja4"]
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "mode", "divert"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "divert_listeners", "2"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "home_networks.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_ids_settings.test", "home_networks.*", "198.51.100.0/24"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "default_packet_size", "1514"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "pattern_matcher", "ac"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "syslog", "true"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "syslog_verbosity", "v"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "log_rotate", "D0"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "log_save_count", "10"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "promiscuous", "false"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "interfaces.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_ids_settings.test", "interfaces.*", "wan"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "syslog_eve", "false"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "log_payload", "false"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "detect_profile", "custom"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "detect_toclient_groups", "5"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "detect_toserver_groups", "30"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "eve_http_enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "eve_http_extended", "true"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "eve_http_dump_all_headers", "both"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "eve_tls_enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "eve_tls_extended", "false"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "eve_tls_session_resumption", "true"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "eve_tls_custom.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_ids_settings.test", "eve_tls_custom.*", "ja4"),
					testAccIDSSettingsDataSourcePairs(),
				),
			},
			{
				Config: testAccIDSSettingsConfig(`
  mode                = "pcap"
  divert_listeners    = 1
  home_networks       = ["192.168.0.0/16", "10.0.0.0/8", "172.16.0.0/12"]
  default_packet_size = -1
  pattern_matcher     = ""
  syslog              = false
  syslog_verbosity    = ""
  log_rotate          = "W0D23"
  log_save_count      = 4

  detect_profile             = ""
  detect_toclient_groups     = -1
  detect_toserver_groups     = -1
  eve_http_enabled           = false
  eve_http_extended          = false
  eve_http_dump_all_headers  = ""
  eve_tls_enabled            = false
  eve_tls_session_resumption = false
  eve_tls_custom             = []
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "mode", "pcap"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "home_networks.#", "3"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "default_packet_size", "-1"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "pattern_matcher", ""),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "log_rotate", "W0D23"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "log_save_count", "4"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "detect_profile", ""),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "detect_toclient_groups", "-1"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "eve_http_dump_all_headers", ""),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "eve_tls_custom.#", "0"),
					testAccIDSSettingsDataSourcePairs(),
				),
			},
		},
	})
}

// eve QUIC logging exists from 26.7.11. The second step drops the attribute
// while changing another one: UseStateForUnknown must keep it known.
func TestAccIDSSettingsResource_EveQUIC(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t); acctest.MinVersionPreCheck(t, "26.7.11") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_ids_settings" "test" {}`,
				ResourceName:       "opnsense_ids_settings.test",
				ImportState:        true,
				ImportStateId:      "ids_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccIDSSettingsConfig(`
  eve_quic_enabled = true
  log_save_count   = 5
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "eve_quic_enabled", "true"),
					testAccIDSSettingsDataSourcePairs(),
				),
			},
			{
				Config: testAccIDSSettingsConfig(`
  log_save_count = 6
`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue("opnsense_ids_settings.test", tfjsonpath.New("eve_quic_enabled"), knownvalue.Bool(true)),
					},
				},
				Check: resource.TestCheckResourceAttr("opnsense_ids_settings.test", "eve_quic_enabled", "true"),
			},
			{
				Config: testAccIDSSettingsConfig(`
  eve_quic_enabled = false
  log_save_count   = 4
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "eve_quic_enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_ids_settings.test", "log_save_count", "4"),
				),
			},
		},
	})
}

func TestAccIDSSettingsResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_ids_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccIDSSettingsDataSourcePairs() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, attr := range []string{"id", "enabled", "mode", "divert_listeners", "promiscuous", "interfaces.#", "home_networks.#",
		"default_packet_size", "pattern_matcher", "syslog", "syslog_eve", "syslog_verbosity", "log_rotate", "log_save_count", "log_payload",
		"detect_profile", "detect_toclient_groups", "detect_toserver_groups", "eve_http_enabled", "eve_http_extended", "eve_http_dump_all_headers",
		"eve_tls_enabled", "eve_tls_extended", "eve_tls_session_resumption", "eve_tls_custom.#", "eve_quic_enabled"} {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_ids_settings.test", attr, "opnsense_ids_settings.test", attr))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testAccIDSSettingsConfig(attrs string) string {
	return fmt.Sprintf(`
resource "opnsense_ids_settings" "test" {%s}

data "opnsense_ids_settings" "test" {
  depends_on = [opnsense_ids_settings.test]
}
`, attrs)
}
