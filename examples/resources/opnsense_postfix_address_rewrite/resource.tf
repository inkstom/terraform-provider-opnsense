resource "opnsense_postfix_address_rewrite" "team" {
  from = "team@example.com"
  to   = ["alice@example.com", "bob@example.com"]
}
