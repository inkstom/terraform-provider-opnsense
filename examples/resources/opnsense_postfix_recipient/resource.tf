resource "opnsense_postfix_recipient" "postmaster" {
  address = "postmaster@example.com"
  action  = "OK"
}
