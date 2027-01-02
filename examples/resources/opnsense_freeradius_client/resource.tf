resource "opnsense_freeradius_client" "access_points" {
  name                          = "access-points"
  secret                        = var.radius_secret
  ip_address                    = "192.0.2.0/24"
  require_message_authenticator = true
}
