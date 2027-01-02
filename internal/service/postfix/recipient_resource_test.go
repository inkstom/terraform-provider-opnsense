package postfix_test

import "testing"

func TestAccPostfixRecipientResource(t *testing.T) {
	// The last step omits every optional attribute: defaults must read back without a diff.
	testObject(t, "opnsense_postfix_recipient",
		objectStep{`enabled = false
  address = "user@tfacc.example.com"
  action  = "OK"`, map[string]string{"enabled": "false", "address": "user@tfacc.example.com", "action": "OK"}},
		objectStep{`address = "spam@tfacc.example.com"
  action  = "REJECT"`, map[string]string{"enabled": "true", "address": "spam@tfacc.example.com", "action": "REJECT"}},
	)
}

func TestAccPostfixRecipientDataSource_NotFound(t *testing.T) {
	testObjectNotFound(t, "opnsense_postfix_recipient")
}
