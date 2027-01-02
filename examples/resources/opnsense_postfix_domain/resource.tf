resource "opnsense_postfix_domain" "example" {
  domain      = "example.com"
  destination = "[192.168.1.25]"
}
