resource "opnsense_snmp_user" "monitoring" {
  username       = "monitoring"
  password       = var.snmp_password
  encryption_key = var.snmp_encryption_key
}
