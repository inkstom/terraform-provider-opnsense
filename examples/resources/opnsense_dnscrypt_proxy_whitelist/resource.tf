resource "opnsense_dnscrypt_proxy_whitelist" "example" {
  name        = "*.example.com"
  description = "Never block example.com"
}
