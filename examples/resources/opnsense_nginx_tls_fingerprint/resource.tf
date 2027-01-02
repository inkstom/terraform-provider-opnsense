resource "opnsense_nginx_tls_fingerprint" "firefox" {
  description = "Firefox"
  user_agent  = "Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0"
  ciphers     = "0x1301:0x1303:0x1302"
  trusted     = true
}
