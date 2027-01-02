import {
  to = opnsense_dnscrypt_proxy_dnsbl.this
  id = "dnscrypt_proxy_dnsbl"
}

resource "opnsense_dnscrypt_proxy_dnsbl" "this" {
  enabled = true
  lists   = ["aa", "sb"]
}
