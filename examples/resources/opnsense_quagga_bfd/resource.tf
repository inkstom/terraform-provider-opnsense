import {
  to = opnsense_quagga_bfd.this
  id = "quagga_bfd"
}

resource "opnsense_quagga_bfd" "this" {
  enabled = true
}
