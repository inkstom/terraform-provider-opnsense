import {
  to = opnsense_telegraf_output.this
  id = "telegraf_output"
}

resource "opnsense_telegraf_output" "this" {
  prometheus_enabled = true
  prometheus_port    = 9273
}
