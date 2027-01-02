import {
  to = opnsense_quagga_rip.this
  id = "quagga_rip"
}

resource "opnsense_quagga_rip" "this" {
  enabled            = true
  version            = 2
  networks           = ["192.0.2.0/24"]
  passive_interfaces = ["wan"]
  redistribute       = ["connected"]
}
