resource "opnsense_quagga_static_route" "example" {
  network = "198.51.100.0/24"
  gateway = "192.0.2.254"
}
