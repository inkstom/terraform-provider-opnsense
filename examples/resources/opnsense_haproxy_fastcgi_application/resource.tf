resource "opnsense_haproxy_fastcgi_application" "php" {
  name      = "php-fpm"
  docroot   = "/var/www/html"
  index     = "index.php"
  path_info = "^(/.+\\.php)(/.*)?$"
}
