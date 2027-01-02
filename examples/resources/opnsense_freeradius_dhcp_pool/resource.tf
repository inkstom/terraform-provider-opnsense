resource "opnsense_freeradius_dhcp_pool" "guests" {
  dns_servers = ["192.0.2.53"]
  netmask     = "255.255.255.0"
  gateway     = "192.0.2.1"
}
