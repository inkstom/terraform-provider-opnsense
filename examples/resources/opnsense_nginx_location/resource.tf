resource "opnsense_nginx_location" "app" {
  description = "app"
  url_pattern = "/"
  upstream    = opnsense_nginx_upstream.app.id
  websocket   = true
}
