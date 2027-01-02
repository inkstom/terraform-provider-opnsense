import {
  to = opnsense_freeradius_ldap.this
  id = "freeradius_ldap"
}

resource "opnsense_freeradius_ldap" "this" {
  protocol      = "LDAPS"
  server        = "ldap.example.com"
  server_port   = 636
  bind_user     = "cn=radius,dc=example,dc=com"
  bind_password = var.ldap_bind_password
  base_dn       = "dc=example,dc=com"
}
