resource "opnsense_haproxy_mailer" "alerts" {
  name         = "alerts"
  mail_servers = ["192.0.2.25:25"]
  sender       = "haproxy@example.com"
  recipient    = "ops@example.com"
  log_level    = "alert"
}
