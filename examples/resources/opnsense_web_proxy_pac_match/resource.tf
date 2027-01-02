resource "opnsense_web_proxy_pac_match" "internal" {
  name       = "internal"
  match_type = "dns_domain_is"
  hostname   = ".example.com"
}
