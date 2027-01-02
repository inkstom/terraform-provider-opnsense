# Static neighbor for a non-broadcast (NBMA) network
resource "opnsense_quagga_ospf_neighbor" "peer" {
  description   = "branch router"
  address       = "192.0.2.2"
  poll_interval = 60
}
