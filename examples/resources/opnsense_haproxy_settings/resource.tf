import {
  to = opnsense_haproxy_settings.this
  id = "haproxy_settings"
}

resource "opnsense_haproxy_settings" "this" {
  enabled                 = true
  hard_stop_after         = "60s"
  tuning_threads          = 2
  defaults_timeout_client = "30s"
}
