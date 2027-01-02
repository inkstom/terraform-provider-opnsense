resource "opnsense_web_proxy_pac_proxy" "office" {
  name       = "office"
  proxy_type = "PROXY"
  url        = "proxy.example.com:3128"
}

resource "opnsense_web_proxy_pac_proxy" "direct" {
  name       = "direct"
  proxy_type = "DIRECT"
}
