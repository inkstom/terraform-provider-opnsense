resource "opnsense_freeradius_avpair" "session_timeout" {
  name     = "Session-Timeout"
  operator = "="
  value    = "3600"
}
