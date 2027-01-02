import {
  to = opnsense_postfix_settings.this
  id = "postfix_settings"
}

resource "opnsense_postfix_settings" "this" {
  enabled          = true
  hostname         = "mail.example.com"
  domain           = "example.com"
  listen_addresses = ["192.168.1.1"]
  listen_port      = 25
  trusted_networks = ["127.0.0.0/8", "192.168.1.0/24"]
  smart_host       = "[smtp.example.net]:587"

  smtp_auth_enabled  = true
  smtp_auth_username = "relay@example.com"
  smtp_auth_password = var.smtp_password
}
