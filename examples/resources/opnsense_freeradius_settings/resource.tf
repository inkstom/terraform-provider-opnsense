import {
  to = opnsense_freeradius_settings.this
  id = "freeradius_settings"
}

resource "opnsense_freeradius_settings" "this" {
  enabled                     = true
  vlan_assignment             = true
  log_destination             = "syslog"
  log_authentication_requests = true
}
