resource "opnsense_haproxy_health_check" "web" {
  name         = "web-health"
  type         = "http"
  http_method  = "get"
  http_uri     = "/healthz"
  http_version = "http11"
  http_host    = "app.example.com"
}
