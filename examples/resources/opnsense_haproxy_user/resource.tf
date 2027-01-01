resource "opnsense_haproxy_user" "alice" {
  name     = "alice"
  password = var.alice_password
}

variable "alice_password" {
  type      = string
  sensitive = true
}
