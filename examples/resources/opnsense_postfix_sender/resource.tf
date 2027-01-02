resource "opnsense_postfix_sender" "spammer" {
  address = "@spam.example.net"
  action  = "REJECT"
}
