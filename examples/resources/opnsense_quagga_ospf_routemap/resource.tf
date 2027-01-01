resource "opnsense_quagga_ospf_routemap" "lan_only" {
  name         = "lan-only"
  action       = "permit"
  route_map_id = 10
  prefix_lists = [opnsense_quagga_ospf_prefixlist.lan.id]
}
