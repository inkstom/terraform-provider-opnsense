resource "opnsense_quagga_bfd_neighbor" "example" {
  description       = "upstream router"
  peer_ip           = "192.0.2.10"
  detect_multiplier = 3
  receive_interval  = 300
  transmit_interval = 300
}
