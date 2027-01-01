import {
  to = opnsense_ipsec_settings.this
  id = "ipsec_settings"
}

resource "opnsense_ipsec_settings" "this" {
  enabled              = true
  passthrough_networks = ["192.168.10.0/24"] # LAN traffic to itself stays out of the tunnels

  # Nested attributes you leave out keep the firewall's current value.
  charon = {
    make_before_break = true
    retransmit_tries  = 3
  }
  syslog = {
    levels = { ike = 2, cfg = 2 } # more detail for IKE and config troubleshooting
  }
}
