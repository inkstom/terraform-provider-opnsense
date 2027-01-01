resource "opnsense_quagga_ospf6_prefixlist" "example" {
  name    = "ipv6-docs"
  number  = 10
  action  = "permit"
  network = "2001:db8::/32 le 64"
}
