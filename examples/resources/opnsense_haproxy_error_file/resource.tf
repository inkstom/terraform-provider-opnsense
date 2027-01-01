resource "opnsense_haproxy_error_file" "maintenance" {
  name    = "maintenance"
  code    = "503"
  content = <<-EOT
    HTTP/1.0 503 Service Unavailable
    Cache-Control: no-cache
    Content-Type: text/plain

    Down for maintenance.
  EOT
}
