resource "opnsense_interfaces_vip" "proxyarp_example_vip" {
  mode        = "proxyarp"
  interface   = "wan"
  network     = "192.168.0.189/32"
  description = "proxyarp example vip"
}

resource "opnsense_interfaces_vip" "ipalias_example_vip" {
  mode        = "ipalias"
  interface   = "wan"
  network     = "192.168.0.166/32"
  description = "ipalias example vip"
}

# `interface` takes the identifier (wan, lan, optN), not the description.
# For an assigned interface, reference the assignment's id.
resource "opnsense_interfaces_vip" "iot_example_vip" {
  mode        = "ipalias"
  interface   = opnsense_interfaces_assignment.iot.id
  network     = "10.30.0.2/32"
  description = "iot example vip"
}

# CARP VIP for an HA pair. Use the same vhid and password on both firewalls,
# and a higher advskew on the backup.
resource "opnsense_interfaces_vip" "carp_example_vip" {
  mode        = "carp"
  interface   = "lan"
  network     = "192.168.1.1/24"
  vhid        = 1
  password    = var.carp_password
  advbase     = 1
  advskew     = 0
  description = "carp example vip"
}

# Unicast CARP, for networks without multicast (e.g. cloud providers).
# Point peer at the other firewall's address.
resource "opnsense_interfaces_vip" "carp_unicast_example_vip" {
  mode        = "carp"
  interface   = "wan"
  network     = "203.0.113.10/24"
  vhid        = 2
  password    = var.carp_password
  peer        = "203.0.113.3"
  description = "unicast carp example vip"

  # Keep HA sync from overwriting the per-node unicast peer.
  no_sync = true
}
