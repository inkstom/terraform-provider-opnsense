resource "opnsense_nginx_security_header" "strict" {
  description                    = "strict"
  referrer                       = "same-origin"
  content_type_options           = true
  strict_transport_security_time = 31536000
}
