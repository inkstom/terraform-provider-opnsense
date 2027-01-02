resource "opnsense_freeradius_realm" "partner" {
  name      = "partner.example.com"
  auth_pool = opnsense_freeradius_home_server_pool.upstream.name
}
