resource "opnsense_web_proxy_remote_blacklist" "example" {
  filename    = "shallalist"
  url         = "https://example.com/blacklists.tar.gz"
  description = "Category blacklist"
}
