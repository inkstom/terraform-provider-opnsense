resource "opnsense_quagga_ospf6_area" "backbone" {
  area_id = "0.0.0.0"
}

resource "opnsense_quagga_ospf6_interface" "example" {
  interface = "lan"
  area      = opnsense_quagga_ospf6_area.backbone.id
  cost      = 10
}
