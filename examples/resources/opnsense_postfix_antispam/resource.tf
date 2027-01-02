import {
  to = opnsense_postfix_antispam.this
  id = "postfix_antispam"
}

resource "opnsense_postfix_antispam" "this" {
  rspamd_enabled        = true
  milter_default_action = "accept"
}
