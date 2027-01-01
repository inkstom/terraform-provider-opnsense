import {
  to = opnsense_quagga_general.this
  id = "quagga_general"
}

resource "opnsense_quagga_general" "this" {
  enabled   = true
  profile   = "traditional"
  log_level = "notifications"
}
