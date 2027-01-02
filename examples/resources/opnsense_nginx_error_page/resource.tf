resource "opnsense_nginx_error_page" "not_found" {
  name         = "not found"
  status_codes = ["404"]
  page_content = "<h1>Nothing here</h1>"
}
