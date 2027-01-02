resource "opnsense_postfix_header_check" "strip_user_agent" {
  expression = "/^\\s*User-Agent/ IGNORE"
  filter     = "WHILE_DELIVERING"
}
