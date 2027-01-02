package tailscale_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has Tailscale disabled with the plugin's defaults; the last step
// puts those back. Tailscale stays disabled throughout, so the only live effect
// is a successful reconfigure that leaves the service disabled.
func TestAccTailscaleSettingsResource(t *testing.T) {
	tailscalePreCheck(t)
	restore := acctest.SnapshotSettings(t, "tailscale/settings/get", "tailscale/settings/set", "tailscale/service/reconfigure")

	const r = "opnsense_tailscale_settings.test"
	config := func(body string) string {
		return `
resource "opnsense_tailscale_settings" "test" {
` + body + `
}

data "opnsense_tailscale_settings" "test" {
  depends_on = [opnsense_tailscale_settings.test]
}
`
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableTailscale),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_tailscale_settings" "test" {}`,
				ResourceName:       r,
				ImportState:        true,
				ImportStateId:      "tailscale_settings",
				ImportStatePersist: true,
			},
			{
				Config: config(`
  enabled              = false
  login_timeout        = 25
  listen_port          = 41642
  accept_dns           = false
  advertise_exit_node  = true
  use_exit_node        = ""
  accept_subnet_routes = true
  ssh_enabled          = true
  snat_subnet_routes   = false
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "enabled", "false"),
					resource.TestCheckResourceAttr(r, "login_timeout", "25"),
					resource.TestCheckResourceAttr(r, "listen_port", "41642"),
					resource.TestCheckResourceAttr(r, "accept_dns", "false"),
					resource.TestCheckResourceAttr(r, "advertise_exit_node", "true"),
					resource.TestCheckResourceAttr(r, "use_exit_node", ""),
					resource.TestCheckResourceAttr(r, "accept_subnet_routes", "true"),
					resource.TestCheckResourceAttr(r, "ssh_enabled", "true"),
					resource.TestCheckResourceAttr(r, "snat_subnet_routes", "false"),
					acctest.DataSourcePairs("opnsense_tailscale_settings"),
					testAccCheckTailscaleDisabled,
				),
			},
			{
				// Only some attributes set: the rest keep the values from the previous step.
				Config: config(`
  login_timeout       = 10
  listen_port         = 41641
  advertise_exit_node = false
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "login_timeout", "10"),
					resource.TestCheckResourceAttr(r, "ssh_enabled", "true"),
					resource.TestCheckResourceAttr(r, "snat_subnet_routes", "false"),
					acctest.DataSourcePairs("opnsense_tailscale_settings"),
				),
			},
			{
				Config: config(`
  enabled              = false
  login_timeout        = 10
  listen_port          = 41641
  accept_dns           = true
  advertise_exit_node  = false
  use_exit_node        = ""
  accept_subnet_routes = false
  ssh_enabled          = false
  snat_subnet_routes   = true
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "accept_dns", "true"),
					resource.TestCheckResourceAttr(r, "snat_subnet_routes", "true"),
					acctest.DataSourcePairs("opnsense_tailscale_settings"),
					testAccCheckTailscaleDisabled,
				),
			},
			{
				ResourceName:      r,
				ImportState:       true,
				ImportStateId:     "tailscale_settings",
				ImportStateVerify: true,
			},
		},
	})
}
