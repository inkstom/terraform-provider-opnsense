# Relay Sonos discovery between two interfaces.
resource "opnsense_udp_broadcast_relay" "sonos" {
  interfaces          = ["lan", "opt1"]
  listen_port         = 1900
  instance_id         = 1
  multicast_addresses = ["239.255.255.250"]
  description         = "Sonos"
}
