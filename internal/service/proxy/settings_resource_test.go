package proxy_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const settingsType = "opnsense_web_proxy_settings"

func settingsConfig(body string) string {
	return `
resource "opnsense_web_proxy_settings" "test" {
` + body + `
}

data "opnsense_web_proxy_settings" "test" {
  depends_on = [opnsense_web_proxy_settings.test]
}
`
}

// Every attribute away from its default, with the proxy switched off so none
// of it (parent proxy, ICAP, SNMP) has to work.
const settingsAllChanged = `
  enabled                             = false
  error_pages                         = "opnsense"
  icp_port                            = 13130
  access_log_enabled                  = false
  store_log_enabled                   = false
  access_log_ignore_hosts             = ["192.0.2.0/24", "2001:db8::/32"]
  access_log_target                   = "syslog"
  alternate_dns_servers               = ["192.0.2.53"]
  forwarded_for_handling              = "delete"
  uri_whitespace_handling             = "encode"
  pinger_enabled                      = false
  via_header                          = true
  suppress_version                    = true
  connect_timeout                     = 30
  visible_email                       = "tfacc@example.com"
  visible_hostname                    = "tfacc-proxy"
  cache_enabled                       = true
  cache_directory                     = "/var/squid/tfacc"
  cache_memory_size                   = 64
  cache_maximum_object_size           = 8
  cache_maximum_object_size_in_memory = 1024
  cache_memory_mode                   = "disk"
  cache_size                          = 200
  cache_swap_timeout                  = 100
  cache_max_swap_rate                 = 200
  cache_slot_size                     = 8192
  cache_linux_packages                = true
  cache_windows_updates               = true
  traffic_enabled                     = true
  traffic_max_download_size           = 2048
  traffic_max_upload_size             = 1024
  traffic_overall_bandwidth           = 10000
  traffic_per_host_bandwidth          = 1000
  parent_proxy_enabled                = true
  parent_proxy_host                   = "192.0.2.10"
  parent_proxy_auth_enabled           = true
  parent_proxy_username               = "tfacc"
  parent_proxy_password               = "tfaccpass"
  parent_proxy_port                   = 3128
  parent_proxy_local_domains          = ["example.com"]
  parent_proxy_local_ips              = ["192.0.2.20"]
  forward_interfaces                  = ["lo0"]
  forward_port                        = 13128
  forward_ssl_bump_port               = 13129
  forward_ssl_inspection              = false
  forward_ssl_sni_only                = false
  forward_ssl_ca                      = ""
  forward_ssl_no_bump_sites           = [".example.com"]
  forward_workers                     = 2
  forward_ssl_cache_size              = 8
  forward_ssl_cert_workers            = 3
  snmp_enabled                        = true
  snmp_port                           = 13401
  snmp_password                       = "tfaccsnmp"
  ftp_interfaces                      = []
  ftp_port                            = 12121
  ftp_transparent_mode                = false
  forward_allow_interface_subnets     = false
  forward_transparent_mode            = false
  acl_allowed_subnets                 = ["192.0.2.0/24"]
  acl_unrestricted                    = ["192.0.2.30"]
  acl_banned_hosts                    = ["192.0.2.40"]
  acl_whitelist_banned_hosts          = false
  acl_whitelist                       = ["example.com", "example.net"]
  acl_blacklist                       = ["example.org"]
  acl_blocked_browsers                = ["^tfacc"]
  acl_blocked_mime_types              = ["video/flv"]
  acl_google_apps_domain              = "example.com"
  acl_youtube_filter                  = "moderate"
  acl_safe_ports                      = ["80:http", "443:https"]
  acl_ssl_ports                       = ["443:https", "8443:alt"]
  icap_enabled                        = true
  icap_request_url                    = "icap://192.0.2.50:1344/reqmod"
  icap_response_url                   = "icap://192.0.2.50:1344/respmod"
  icap_send_client_ip                 = false
  icap_send_username                  = true
  icap_encode_username                = true
  icap_username_header                = "X-Tfacc-User"
  icap_preview_enabled                = false
  icap_preview_size                   = 2048
  icap_options_ttl                    = 120
  icap_exclude                        = ["example.com"]
  auth_methods                        = ["Local Database"]
  auth_enforce_groups                 = ["1999"]
  auth_prompt                         = "tfacc prompt"
  auth_credentials_ttl                = 4
  auth_processes                      = 6
`

// The os-squid defaults, which the test VM and CI start from.
const settingsDefaults = `
  enabled                             = false
  error_pages                         = ""
  icp_port                            = -1
  access_log_enabled                  = true
  store_log_enabled                   = true
  access_log_ignore_hosts             = []
  access_log_target                   = ""
  alternate_dns_servers               = []
  forwarded_for_handling              = ""
  uri_whitespace_handling             = ""
  pinger_enabled                      = true
  via_header                          = false
  suppress_version                    = false
  connect_timeout                     = -1
  visible_email                       = ""
  visible_hostname                    = ""
  cache_enabled                       = false
  cache_directory                     = "/var/squid/cache"
  cache_memory_size                   = 256
  cache_maximum_object_size           = -1
  cache_maximum_object_size_in_memory = -1
  cache_memory_mode                   = ""
  cache_size                          = 100
  cache_swap_timeout                  = -1
  cache_max_swap_rate                 = -1
  cache_slot_size                     = -1
  cache_linux_packages                = false
  cache_windows_updates               = false
  traffic_enabled                     = false
  traffic_max_download_size           = -1
  traffic_max_upload_size             = -1
  traffic_overall_bandwidth           = -1
  traffic_per_host_bandwidth          = -1
  parent_proxy_enabled                = false
  parent_proxy_host                   = ""
  parent_proxy_auth_enabled           = false
  parent_proxy_username               = "username"
  parent_proxy_password               = "password"
  parent_proxy_port                   = -1
  parent_proxy_local_domains          = []
  parent_proxy_local_ips              = []
  forward_interfaces                  = []
  forward_port                        = 3128
  forward_ssl_bump_port               = 3129
  forward_ssl_inspection              = false
  forward_ssl_sni_only                = false
  forward_ssl_ca                      = ""
  forward_ssl_no_bump_sites           = []
  forward_workers                     = -1
  forward_ssl_cache_size              = 4
  forward_ssl_cert_workers            = 5
  snmp_enabled                        = false
  snmp_port                           = 3401
  snmp_password                       = "public"
  ftp_interfaces                      = []
  ftp_port                            = 2121
  ftp_transparent_mode                = false
  forward_allow_interface_subnets     = true
  forward_transparent_mode            = false
  acl_allowed_subnets                 = []
  acl_unrestricted                    = []
  acl_banned_hosts                    = []
  acl_whitelist_banned_hosts          = true
  acl_whitelist                       = []
  acl_blacklist                       = []
  acl_blocked_browsers                = []
  acl_blocked_mime_types              = []
  acl_google_apps_domain              = ""
  acl_youtube_filter                  = ""
  acl_safe_ports                      = ["80:http", "21:ftp", "443:https", "70:gopher", "210:wais", "1025-65535:unregistered ports", "280:http-mgmt", "488:gss-http", "591:filemaker", "777:multiling http"]
  acl_ssl_ports                       = ["443:https"]
  icap_enabled                        = false
  icap_request_url                    = ""
  icap_response_url                   = ""
  icap_send_client_ip                 = true
  icap_send_username                  = false
  icap_encode_username                = false
  icap_username_header                = "X-Username"
  icap_preview_enabled                = true
  icap_preview_size                   = 1024
  icap_options_ttl                    = 60
  icap_exclude                        = []
  auth_methods                        = []
  auth_enforce_groups                 = []
  auth_prompt                         = ""
  auth_credentials_ttl                = -1
  auth_processes                      = -1
`

// Squid runs only in the live step, bound to lo0 (127.0.0.1 and ::1) on a
// high port; transparent mode stays off. CheckDestroy switches it off again
// even when a step fails, and the last step puts the plugin defaults back.
func TestAccWebProxySettingsResource(t *testing.T) {
	proxyPreCheck(t)
	restore := acctest.SnapshotSettings(t, "proxy/settings/get", "proxy/settings/set", "proxy/service/reconfigure")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableSquid),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_web_proxy_settings" "test" {}`,
				ResourceName:       "opnsense_web_proxy_settings.test",
				ImportState:        true,
				ImportStateId:      "web_proxy_settings",
				ImportStatePersist: true,
			},
			// Live: Squid listens on the loopback address only.
			{
				Config: settingsConfig(`
  enabled            = true
  forward_interfaces = ["lo0"]
  forward_port       = 13128
  visible_hostname   = "tfacc-proxy"
  suppress_version   = true
  acl_whitelist      = ["example.com"]
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(settingsType+".test", "enabled", "true"),
					resource.TestCheckResourceAttr(settingsType+".test", "forward_port", "13128"),
					resource.TestCheckTypeSetElemAttr(settingsType+".test", "forward_interfaces.*", "lo0"),
					resource.TestCheckResourceAttr(settingsType+".test", "forward_transparent_mode", "false"),
					resource.TestCheckResourceAttr(settingsType+".test", "access_log_enabled", "true"),
					resource.TestCheckResourceAttr(settingsType+".test", "acl_ssl_ports.#", "1"),
					acctest.DataSourcePairs(settingsType),
					testAccCheckSquid("running", "127.0.0.1:13128", true),
				),
			},
			{
				Config: settingsConfig(settingsAllChanged),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(settingsType+".test", "error_pages", "opnsense"),
					resource.TestCheckResourceAttr(settingsType+".test", "icp_port", "13130"),
					resource.TestCheckResourceAttr(settingsType+".test", "access_log_ignore_hosts.#", "2"),
					resource.TestCheckResourceAttr(settingsType+".test", "access_log_target", "syslog"),
					resource.TestCheckResourceAttr(settingsType+".test", "cache_memory_mode", "disk"),
					resource.TestCheckResourceAttr(settingsType+".test", "cache_slot_size", "8192"),
					resource.TestCheckResourceAttr(settingsType+".test", "traffic_per_host_bandwidth", "1000"),
					resource.TestCheckResourceAttr(settingsType+".test", "parent_proxy_password", "tfaccpass"),
					resource.TestCheckResourceAttr(settingsType+".test", "forward_workers", "2"),
					resource.TestCheckResourceAttr(settingsType+".test", "snmp_password", "tfaccsnmp"),
					resource.TestCheckResourceAttr(settingsType+".test", "acl_youtube_filter", "moderate"),
					resource.TestCheckTypeSetElemAttr(settingsType+".test", "acl_ssl_ports.*", "8443:alt"),
					resource.TestCheckResourceAttr(settingsType+".test", "icap_username_header", "X-Tfacc-User"),
					resource.TestCheckTypeSetElemAttr(settingsType+".test", "auth_methods.*", "Local Database"),
					resource.TestCheckTypeSetElemAttr(settingsType+".test", "auth_enforce_groups.*", "1999"),
					resource.TestCheckResourceAttr(settingsType+".test", "auth_processes", "6"),
					acctest.DataSourcePairs(settingsType),
					testAccCheckSquid("disabled", "127.0.0.1:13128", false),
				),
			},
			{
				Config: settingsConfig(settingsDefaults),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(settingsType+".test", "icp_port", "-1"),
					resource.TestCheckResourceAttr(settingsType+".test", "acl_safe_ports.#", "10"),
					resource.TestCheckResourceAttr(settingsType+".test", "forward_interfaces.#", "0"),
					resource.TestCheckResourceAttr(settingsType+".test", "parent_proxy_username", "username"),
					acctest.DataSourcePairs(settingsType),
					testAccCheckSquid("disabled", "127.0.0.1:13128", false),
				),
			},
		},
	})
}

func TestAccWebProxySettingsResource_CreateBlocked(t *testing.T) {
	proxyPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_web_proxy_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
