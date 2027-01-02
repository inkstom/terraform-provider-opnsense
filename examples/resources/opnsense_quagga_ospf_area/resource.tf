resource "opnsense_quagga_ospf_area" "backbone" {
  area_id = "0.0.0.0"
}

resource "opnsense_quagga_ospf_area" "branch" {
  area_id        = "0.0.0.1"
  type           = "stub"
  ranges         = ["198.51.100.0/23"]
  prefix_list_in = opnsense_quagga_ospf_prefixlist.lan.id
}
