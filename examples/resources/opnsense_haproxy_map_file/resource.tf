resource "opnsense_haproxy_map_file" "hosts" {
  name    = "hosts"
  type    = "dom"
  content = <<-EOT
    app.example.com backend_app
    api.example.com backend_api
  EOT
}
