resource "opnsense_freeradius_home_server" "upstream" {
  name           = "upstream"
  type           = "auth"
  ipv4_address   = "192.0.2.10"
  secret         = var.upstream_radius_secret
  source_address = "0.0.0.0"
}
