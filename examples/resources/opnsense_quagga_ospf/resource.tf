import {
  to = opnsense_quagga_ospf.this
  id = "quagga_ospf"
}

resource "opnsense_quagga_ospf" "this" {
  enabled   = true
  router_id = "192.0.2.1"
}
