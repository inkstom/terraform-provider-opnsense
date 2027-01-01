resource "opnsense_haproxy_resolver" "dns" {
  name        = "dns"
  nameservers = ["192.0.2.53:53", "tcp@192.0.2.54:53"]
  hold_valid  = "10s"
}
