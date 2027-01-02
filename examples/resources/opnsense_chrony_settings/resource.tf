import {
  to = opnsense_chrony_settings.this
  id = "chrony_settings"
}

resource "opnsense_chrony_settings" "this" {
  enabled          = true
  peers            = ["0.opnsense.pool.ntp.org", "1.opnsense.pool.ntp.org"]
  allowed_networks = ["192.168.1.0/24"]
}
