resource "opnsense_nginx_limit_zone" "per_client" {
  description = "per client"
  rate        = 10
  rate_unit   = "r/s"
}
