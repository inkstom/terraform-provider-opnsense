resource "opnsense_nginx_stream_server" "ssh" {
  listen_addresses = ["2222"]
  upstream         = opnsense_nginx_upstream.ssh.id
}
