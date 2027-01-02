# Drop all traffic from one host (in IPS mode; IDS mode only alerts).
resource "opnsense_ids_user_rule" "block_host" {
  source      = "192.0.2.10"
  action      = "drop"
  description = "Block compromised host"
}

# Alert on TLS sessions that present a known certificate.
resource "opnsense_ids_user_rule" "bad_cert" {
  fingerprint = "B5:E1:B3:70:5E:7C:FF:EB:92:C4:29:E5:5B:AC:2F:AE:70:17:E9:9E"
  description = "Known bad certificate"
}
