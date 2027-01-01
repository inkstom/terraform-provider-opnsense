resource "opnsense_dnscrypt_proxy_forwarder" "corp" {
  domain     = "corp.example.com"
  dns_server = "192.168.1.53"
}
