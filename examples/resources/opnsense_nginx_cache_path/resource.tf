resource "opnsense_nginx_cache_path" "app" {
  path     = "/var/cache/nginx/app"
  size     = 50
  max_size = 1
  inactive = 60
}
