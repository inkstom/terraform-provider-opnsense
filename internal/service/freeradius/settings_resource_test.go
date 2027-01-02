package freeradius_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has FreeRADIUS disabled with the plugin's defaults; the last
// step puts those back. The middle step starts radiusd with one object of
// each kind it renders (client, user with an AVPair, proxy home server, pool
// and realm) and the vendor attribute switches on, so "running" proves
// radiusd accepts the configuration the resources produce. The home server
// and pool set source_address and virtual_server because the plugin renders
// empty values as invalid lines.
func TestAccFreeradiusSettingsResource(t *testing.T) {
	freeradiusPreCheck(t)
	restore := acctest.SnapshotSettings(t, "freeradius/general/get", "freeradius/general/set", "freeradius/service/reconfigure")

	const objects = `
resource "opnsense_freeradius_client" "test" {
  name       = "tfacc-client"
  secret     = "tfacc-secret"
  ip_address = "127.0.0.1"
}

resource "opnsense_freeradius_avpair" "test" {
  name     = "Reply-Message"
  operator = "="
  value    = "tfacc"
}

resource "opnsense_freeradius_user" "test" {
  username             = "tfacc-user"
  password             = "tfacc-pass"
  vlan                 = 30
  simultaneous_use     = 1
  exos_vlan_untagged   = 30
  wispr_bw_max_up      = 1000000
  chillispot_bw_max_up = 1000
  mikrotik_vlan_id     = 30
  mikrotik_vlan_type   = 0
  max_daily_session    = 3600
  avpairs              = [opnsense_freeradius_avpair.test.id]
}

resource "opnsense_freeradius_home_server" "test" {
  name           = "tfacc-hs"
  type           = "auth"
  ipv4_address   = "192.0.2.50"
  secret         = "tfacc-hs-secret"
  source_address = "0.0.0.0"
}

resource "opnsense_freeradius_home_server_pool" "test" {
  name           = "tfacc-pool"
  virtual_server = "default"
  home_servers   = [opnsense_freeradius_home_server.test.name]
}

resource "opnsense_freeradius_realm" "test" {
  name      = "tfacc.example.com"
  auth_pool = opnsense_freeradius_home_server_pool.test.name
}
`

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
				Config: `
resource "opnsense_freeradius_settings" "test" {
  enabled                     = true
  vlan_assignment             = true
  fallback_vlan_enabled       = true
  fallback_vlan_id            = 99
  fallback_tunnel_password    = "tfacc-tunnel"
  exos_attributes             = true
  wispr_attributes            = true
  chillispot_attributes       = true
  mikrotik_attributes         = true
  daily_session_limit         = true
  log_destination             = "syslog"
  log_authentication_requests = true
  log_bad_passwords           = true
  log_good_passwords          = true
  mysql_server                = "192.0.2.5"
  mysql_port                  = 3307
  mysql_user                  = "tfacc"
  mysql_password              = "tfacc-mysql"
  mysql_database              = "tfacc"
  fallback_proxy              = true

  depends_on = [opnsense_freeradius_client.test, opnsense_freeradius_user.test, opnsense_freeradius_realm.test]
}
` + objects + `
data "opnsense_freeradius_settings" "test" {
  depends_on = [opnsense_freeradius_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_freeradius_settings.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_freeradius_settings.test", "fallback_vlan_id", "99"),
					resource.TestCheckResourceAttr("opnsense_freeradius_settings.test", "fallback_tunnel_password", "tfacc-tunnel"),
					resource.TestCheckResourceAttr("opnsense_freeradius_settings.test", "log_destination", "syslog"),
					resource.TestCheckResourceAttr("opnsense_freeradius_settings.test", "mysql_port", "3307"),
					resource.TestCheckResourceAttr("opnsense_freeradius_settings.test", "mysql_password", "tfacc-mysql"),
					resource.TestCheckResourceAttr("opnsense_freeradius_settings.test", "sqlite_enabled", "false"),
					acctest.DataSourcePairs("opnsense_freeradius_settings"),
					testAccCheckRadiusdStatus("running"),
				),
			},
			{
				Config: `
resource "opnsense_freeradius_settings" "test" {
  enabled                     = false
  vlan_assignment             = false
  fallback_vlan_enabled       = false
  fallback_vlan_all_requests  = false
  fallback_vlan_id            = -1
  fallback_tunnel_password    = ""
  ldap_enabled                = false
  exos_attributes             = false
  wispr_attributes            = false
  chillispot_attributes       = false
  mikrotik_attributes         = false
  sqlite_enabled              = false
  daily_session_limit         = false
  log_destination             = "files"
  log_authentication_requests = false
  log_bad_passwords           = false
  log_good_passwords          = false
  dhcp_enabled                = false
  dhcp_listen_address         = ""
  mysql_enabled               = false
  mysql_server                = "127.0.0.1"
  mysql_port                  = 3306
  mysql_user                  = "radius"
  mysql_password              = "radpass"
  mysql_database              = "radius"
  fallback_proxy              = false
}

data "opnsense_freeradius_settings" "test" {
  depends_on = [opnsense_freeradius_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_freeradius_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_freeradius_settings.test", "fallback_vlan_id", "-1"),
					resource.TestCheckResourceAttr("opnsense_freeradius_settings.test", "log_destination", "files"),
					acctest.DataSourcePairs("opnsense_freeradius_settings"),
					testAccCheckRadiusdStatus("disabled"),
				),
			},
		},
	})
}
