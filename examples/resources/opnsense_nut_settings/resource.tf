import {
  to = opnsense_nut_settings.this
  id = "nut_settings"
}

resource "opnsense_nut_settings" "this" {
  enabled          = true
  mode             = "standalone"
  name             = "ups1"
  admin_password   = var.nut_admin_password
  monitor_password = var.nut_monitor_password
  usbhid_enabled   = true
  usbhid_args      = ["port=auto"]
}
