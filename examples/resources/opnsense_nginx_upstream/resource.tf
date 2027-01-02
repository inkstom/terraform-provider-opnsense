resource "opnsense_nginx_upstream_server" "app1" {
  description = "app1"
  server      = "192.0.2.10"
  port        = 8080
  priority    = 1
}

resource "opnsense_nginx_upstream" "app" {
  description = "app"
  servers     = [opnsense_nginx_upstream_server.app1.id]
}
