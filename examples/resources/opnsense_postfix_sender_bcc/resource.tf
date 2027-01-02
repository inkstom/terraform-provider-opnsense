resource "opnsense_postfix_sender_bcc" "ceo" {
  address = "ceo@example.com"
  bcc     = "archive@example.com"
}
