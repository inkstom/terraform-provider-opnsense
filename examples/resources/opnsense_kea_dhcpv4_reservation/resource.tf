resource "opnsense_kea_dhcpv4_reservation" "example" {
  subnet_id = opnsense_kea_dhcpv4_subnet.lan.id

  ip_address  = "10.8.2.102"
  mac_address = "00:25:96:12:34:55"

  description = "example host"
}

resource "opnsense_kea_dhcpv4_subnet" "lan" {
  subnet      = "10.8.0.0/16"
  description = "LAN"
}

# PXE boot values sent in the BOOTP header (OPNsense 26.7.11 and later)
resource "opnsense_kea_dhcpv4_reservation" "pxe" {
  subnet_id = opnsense_kea_dhcpv4_subnet.lan.id

  ip_address  = "10.8.2.103"
  mac_address = "00:25:96:12:34:56"

  next_server     = "10.8.0.5"
  server_hostname = "boot.example.com"
  boot_file_name  = "pxelinux.0"
}
