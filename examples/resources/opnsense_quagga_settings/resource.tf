import {
  to = opnsense_quagga_settings.this
  id = "quagga_settings"
}

resource "opnsense_quagga_settings" "this" {
  enabled   = true
  profile   = "traditional"
  log_level = "notifications"
}
