import {
  to = opnsense_web_proxy_settings.this
  id = "web_proxy_settings"
}

resource "opnsense_web_proxy_settings" "this" {
  enabled             = true
  forward_interfaces  = ["lan"]
  forward_port        = 3128
  acl_allowed_subnets = ["192.168.1.0/24"]
  acl_blacklist       = ["example.com"]
  suppress_version    = true
}
