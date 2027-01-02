resource "opnsense_quagga_ospf_network" "lan" {
  ip_address = "192.0.2.0"
  netmask    = 24
  area       = opnsense_quagga_ospf_area.backbone.id
}
