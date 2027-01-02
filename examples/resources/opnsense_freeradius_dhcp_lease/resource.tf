resource "opnsense_freeradius_dhcp_lease" "printer" {
  mac_address = "02:00:00:00:00:01"
  ip_address  = "192.0.2.40"
}
