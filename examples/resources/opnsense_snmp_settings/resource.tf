import {
  to = opnsense_snmp_settings.this
  id = "snmp_settings"
}

resource "opnsense_snmp_settings" "this" {
  enabled          = true
  community        = var.snmp_community
  location         = "Server room"
  contact          = "NOC team"
  listen_addresses = ["192.168.1.1"]
}
