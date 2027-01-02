resource "opnsense_freeradius_home_server_pool" "upstream" {
  name           = "upstream-pool"
  type           = "fail-over"
  virtual_server = "default"
  home_servers   = [opnsense_freeradius_home_server.upstream.name]
}
