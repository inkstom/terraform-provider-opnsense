resource "opnsense_dnscrypt_proxy_override" "intranet" {
  name        = "intranet.example.com"
  destination = "192.168.1.10"
}
