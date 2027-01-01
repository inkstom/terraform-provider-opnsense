resource "opnsense_quagga_ospf_interface" "lan" {
  interface    = "lan"
  area         = opnsense_quagga_ospf_area.backbone.id
  network_type = "point-to-point"
  auth_type    = "message-digest"
  auth_key     = var.ospf_md5_key
  cost         = 10
}
