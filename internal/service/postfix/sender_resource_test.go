package postfix_test

import "testing"

func TestAccPostfixSenderResource(t *testing.T) {
	// The last step omits every optional attribute: defaults must read back without a diff.
	testObject(t, "opnsense_postfix_sender",
		objectStep{`enabled = false
  address = "spam@tfacc.example.com"
  action  = "REJECT"`, map[string]string{"enabled": "false", "address": "spam@tfacc.example.com", "action": "REJECT"}},
		objectStep{`address = "@tfacc.example.com"
  action  = "OK"`, map[string]string{"enabled": "true", "address": "@tfacc.example.com", "action": "OK"}},
	)
}

func TestAccPostfixSenderDataSource_NotFound(t *testing.T) {
	testObjectNotFound(t, "opnsense_postfix_sender")
}
