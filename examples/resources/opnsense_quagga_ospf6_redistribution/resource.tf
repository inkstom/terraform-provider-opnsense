resource "opnsense_quagga_ospf6_routemap" "example" {
  name         = "ipv6-static"
  route_map_id = 10
}

resource "opnsense_quagga_ospf6_redistribution" "example" {
  description  = "Static routes"
  redistribute = "static"
  route_map    = opnsense_quagga_ospf6_routemap.example.id
}
