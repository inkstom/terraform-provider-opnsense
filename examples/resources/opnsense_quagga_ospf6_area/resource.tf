resource "opnsense_quagga_ospf6_prefixlist" "example" {
  name    = "ipv6-docs"
  number  = 10
  network = "2001:db8::/32"
}

resource "opnsense_quagga_ospf6_area" "example" {
  area_id        = "0.0.0.1"
  type           = "nssa"
  ranges         = ["2001:db8:1::/48"]
  prefix_list_in = opnsense_quagga_ospf6_prefixlist.example.id
}
