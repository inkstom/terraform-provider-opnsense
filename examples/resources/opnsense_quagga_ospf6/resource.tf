import {
  to = opnsense_quagga_ospf6.this
  id = "quagga_ospf6"
}

resource "opnsense_quagga_ospf6" "this" {
  enabled   = true
  router_id = "192.0.2.1"
  originate = true
}
