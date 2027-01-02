# Proxy app.example.com on a high port through the location above.
resource "opnsense_nginx_http_server" "app" {
  server_names          = ["app.example.com"]
  listen_http_addresses = ["8080", "[::]:8080"]
  locations             = [opnsense_nginx_location.app.id]
}
