import {
  to = opnsense_quagga_static.this
  id = "quagga_static"
}

resource "opnsense_quagga_static" "this" {
  enabled = true
}
