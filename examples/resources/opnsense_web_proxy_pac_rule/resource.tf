# Everything outside example.com goes through the office proxy, with a
# direct connection as the fallback.
resource "opnsense_web_proxy_pac_rule" "external" {
  description = "External sites"
  matches     = [opnsense_web_proxy_pac_match.internal.id]
  join_type   = "and"
  match_type  = "unless"
  proxies = [
    opnsense_web_proxy_pac_proxy.office.id,
    opnsense_web_proxy_pac_proxy.direct.id,
  ]
}
