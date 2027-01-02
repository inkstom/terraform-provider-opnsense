resource "opnsense_nginx_syslog_target" "central" {
  description = "central syslog"
  host        = "192.0.2.50"
  facility    = "local3"
}
