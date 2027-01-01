resource "opnsense_quagga_ospf6_prefixlist" "example" {
  name    = "ipv6-docs"
  number  = 10
  network = "2001:db8::/32"
}

resource "opnsense_quagga_ospf6_routemap" "example" {
  name         = "ipv6-docs"
  action       = "permit"
  route_map_id = 10
  prefix_lists = [opnsense_quagga_ospf6_prefixlist.example.id]
  set          = "metric 100"
}
