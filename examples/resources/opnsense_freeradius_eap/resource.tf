import {
  to = opnsense_freeradius_eap.this
  id = "freeradius_eap"
}

resource "opnsense_freeradius_eap" "this" {
  default_eap_type = "peap"
  tls_min_version  = "1.2"
  tls_max_version  = "1.3"
}
