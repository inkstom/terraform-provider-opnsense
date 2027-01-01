import {
  to = opnsense_netbird_settings.this
  id = "netbird_settings"
}

resource "opnsense_netbird_settings" "this" {
  enabled          = true
  wireguard_port   = 51820
  firewall_enabled = true
  ssh_enabled      = false
  log_level        = "info"
}
