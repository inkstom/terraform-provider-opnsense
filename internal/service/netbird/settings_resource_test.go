package netbird_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has NetBird disabled with the plugin's defaults; the last step
// puts those back. NetBird stays disabled throughout, so the only live effect
// is a successful reconfigure that leaves the service disabled.
func TestAccNetbirdSettingsResource(t *testing.T) {
	netbirdPreCheck(t)
	restore := acctest.SnapshotSettings(t, "netbird/settings/get", "netbird/settings/set", "netbird/service/reconfigure")

	const r = "opnsense_netbird_settings.test"
	config := func(body string) string {
		return `
resource "opnsense_netbird_settings" "test" {
` + body + `
}

data "opnsense_netbird_settings" "test" {
  depends_on = [opnsense_netbird_settings.test]
}
`
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableNetbird),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_netbird_settings" "test" {}`,
				ResourceName:       r,
				ImportState:        true,
				ImportStateId:      "netbird_settings",
				ImportStatePersist: true,
			},
			{
				Config: config(`
  enabled                      = false
  wireguard_port               = 51821
  ip_mapping                   = "192.0.2.1/10.0.0.1"
  firewall_enabled             = false
  firewall_block_inbound       = true
  ssh_enabled                  = true
  ssh_root_login               = true
  ssh_sftp                     = true
  ssh_local_port_forwarding    = true
  ssh_remote_port_forwarding   = true
  ssh_auth                     = false
  dns_enabled                  = false
  routing_access_lan           = false
  routing_accept_client_routes = false
  routing_accept_server_routes = false
  rosenpass_enabled            = true
  rosenpass_permissive         = true
  log_level                    = "debug"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "enabled", "false"),
					resource.TestCheckResourceAttr(r, "wireguard_port", "51821"),
					resource.TestCheckResourceAttr(r, "ip_mapping", "192.0.2.1/10.0.0.1"),
					resource.TestCheckResourceAttr(r, "firewall_enabled", "false"),
					resource.TestCheckResourceAttr(r, "firewall_block_inbound", "true"),
					resource.TestCheckResourceAttr(r, "ssh_enabled", "true"),
					resource.TestCheckResourceAttr(r, "ssh_root_login", "true"),
					resource.TestCheckResourceAttr(r, "ssh_sftp", "true"),
					resource.TestCheckResourceAttr(r, "ssh_local_port_forwarding", "true"),
					resource.TestCheckResourceAttr(r, "ssh_remote_port_forwarding", "true"),
					resource.TestCheckResourceAttr(r, "ssh_auth", "false"),
					resource.TestCheckResourceAttr(r, "dns_enabled", "false"),
					resource.TestCheckResourceAttr(r, "routing_access_lan", "false"),
					resource.TestCheckResourceAttr(r, "routing_accept_client_routes", "false"),
					resource.TestCheckResourceAttr(r, "routing_accept_server_routes", "false"),
					resource.TestCheckResourceAttr(r, "rosenpass_enabled", "true"),
					resource.TestCheckResourceAttr(r, "rosenpass_permissive", "true"),
					resource.TestCheckResourceAttr(r, "log_level", "debug"),
					acctest.DataSourcePairs("opnsense_netbird_settings"),
					testAccCheckNetbirdDisabled,
				),
			},
			{
				Config: config(`
  enabled                      = false
  wireguard_port               = 51820
  ip_mapping                   = ""
  firewall_enabled             = true
  firewall_block_inbound       = false
  ssh_enabled                  = false
  ssh_root_login               = false
  ssh_sftp                     = false
  ssh_local_port_forwarding    = false
  ssh_remote_port_forwarding   = false
  ssh_auth                     = true
  dns_enabled                  = true
  routing_access_lan           = true
  routing_accept_client_routes = true
  routing_accept_server_routes = true
  rosenpass_enabled            = false
  rosenpass_permissive         = false
  log_level                    = "info"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "wireguard_port", "51820"),
					resource.TestCheckResourceAttr(r, "ip_mapping", ""),
					resource.TestCheckResourceAttr(r, "log_level", "info"),
					acctest.DataSourcePairs("opnsense_netbird_settings"),
					testAccCheckNetbirdDisabled,
				),
			},
			{
				ResourceName:      r,
				ImportState:       true,
				ImportStateId:     "netbird_settings",
				ImportStateVerify: true,
			},
		},
	})
}
