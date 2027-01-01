# Advertise the LAN to the tailnet.
resource "opnsense_tailscale_subnet" "lan" {
  subnet      = "192.168.1.0/24"
  description = "LAN"
}
