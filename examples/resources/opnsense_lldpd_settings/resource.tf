import {
  to = opnsense_lldpd_settings.this
  id = "lldpd_settings"
}

resource "opnsense_lldpd_settings" "this" {
  enabled           = true
  cdp               = true
  interface_pattern = "igb*,!igb0"
}
