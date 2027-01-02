# Drop instead of alert for one rule of a downloaded ruleset.
resource "opnsense_ids_rule_adjustment" "drop_sid" {
  sid    = 2013028
  action = "drop"
}

# Disable a noisy rule.
resource "opnsense_ids_rule_adjustment" "quiet" {
  sid     = 2210045
  enabled = false
}
