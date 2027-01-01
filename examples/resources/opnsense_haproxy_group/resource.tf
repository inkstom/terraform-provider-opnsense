resource "opnsense_haproxy_user" "alice" {
  name     = "alice"
  password = var.alice_password
}

resource "opnsense_haproxy_group" "admins" {
  name         = "admins"
  members      = [opnsense_haproxy_user.alice.id]
  add_userlist = true
}

variable "alice_password" {
  type      = string
  sensitive = true
}
