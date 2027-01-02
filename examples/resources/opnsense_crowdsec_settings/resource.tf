import {
  to = opnsense_crowdsec_settings.this
  id = "crowdsec_settings"
}

resource "opnsense_crowdsec_settings" "this" {
  agent_enabled            = true
  lapi_enabled             = true
  firewall_bouncer_enabled = true
  rules_enabled            = true
  rules_log                = false
  lapi_listen_address      = "127.0.0.1"
  lapi_listen_port         = 8080
}
