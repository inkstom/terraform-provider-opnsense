resource "opnsense_postfix_recipient_bcc" "sales" {
  address = "sales@example.com"
  bcc     = "archive@example.com"
}
