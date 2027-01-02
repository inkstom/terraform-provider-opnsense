package postfix_test

import "testing"

func TestAccPostfixRecipientBccResource(t *testing.T) {
	// The last step omits every optional attribute: defaults must read back without a diff.
	testObject(t, "opnsense_postfix_recipient_bcc",
		objectStep{`enabled = false
  address = "user@tfacc.example.com"
  bcc     = "archive@tfacc.example.com"`, map[string]string{"enabled": "false", "address": "user@tfacc.example.com", "bcc": "archive@tfacc.example.com"}},
		objectStep{`address = "other@tfacc.example.com"
  bcc     = "audit@tfacc.example.com"`, map[string]string{"enabled": "true", "address": "other@tfacc.example.com", "bcc": "audit@tfacc.example.com"}},
	)
}

func TestAccPostfixRecipientBccDataSource_NotFound(t *testing.T) {
	testObjectNotFound(t, "opnsense_postfix_recipient_bcc")
}
