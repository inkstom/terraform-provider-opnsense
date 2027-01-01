# Advertise connected networks that match the route map over OSPF
resource "opnsense_quagga_ospf_redistribution" "connected" {
  redistribute = "connected"
  route_map    = opnsense_quagga_ospf_routemap.lan_only.id
}
