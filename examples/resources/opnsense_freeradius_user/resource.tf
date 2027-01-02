resource "opnsense_freeradius_avpair" "welcome" {
  name     = "Reply-Message"
  operator = "="
  value    = "Welcome"
}

resource "opnsense_freeradius_user" "alice" {
  username    = "alice"
  password    = var.alice_password
  description = "Alice"
  vlan        = 20
  avpairs     = [opnsense_freeradius_avpair.welcome.id]
}
