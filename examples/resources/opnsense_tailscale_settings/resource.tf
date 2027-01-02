import {
  to = opnsense_tailscale_settings.this
  id = "tailscale_settings"
}

resource "opnsense_tailscale_settings" "this" {
  enabled              = true
  listen_port          = 41641
  accept_dns           = false
  accept_subnet_routes = true
}
