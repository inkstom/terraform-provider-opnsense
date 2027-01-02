resource "opnsense_postfix_sender_canonical" "internal" {
  from = "@internal.example.com"
  to   = "@example.com"
}
