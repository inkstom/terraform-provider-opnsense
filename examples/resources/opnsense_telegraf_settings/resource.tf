import {
  to = opnsense_telegraf_settings.this
  id = "telegraf_settings"
}

resource "opnsense_telegraf_settings" "this" {
  enabled  = true
  interval = 30
}
