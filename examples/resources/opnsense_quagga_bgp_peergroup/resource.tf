resource "opnsense_quagga_bgp_peergroup" "example" {
  name          = "dynamic-peers"
  remote_as     = 65001
  family        = ["ipv4", "ipv6"]
  listen_ranges = ["192.0.2.0/24"]
  next_hop_self = true
}
