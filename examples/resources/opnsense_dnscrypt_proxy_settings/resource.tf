import {
  to = opnsense_dnscrypt_proxy_settings.this
  id = "dnscrypt_proxy_settings"
}

resource "opnsense_dnscrypt_proxy_settings" "this" {
  enabled          = true
  listen_addresses = ["127.0.0.1:5353"]
  require_dnssec   = true
  require_nolog    = true
  server_list      = ["cloudflare", "quad9-dnscrypt-ip4-filter-pri"]
}
