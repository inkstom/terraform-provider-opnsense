package postfix_test

import "testing"

func TestAccPostfixSenderCanonicalResource(t *testing.T) {
	// The last step omits every optional attribute: defaults must read back without a diff.
	testObject(t, "opnsense_postfix_sender_canonical",
		objectStep{`enabled = false
  from    = "root@tfacc.example.com"
  to      = "admin@tfacc.example.com"`, map[string]string{"enabled": "false", "from": "root@tfacc.example.com", "to": "admin@tfacc.example.com"}},
		objectStep{`from = "@tfacc.internal.example.com"
  to   = "@tfacc.example.com"`, map[string]string{"enabled": "true", "from": "@tfacc.internal.example.com", "to": "@tfacc.example.com"}},
	)
}

func TestAccPostfixSenderCanonicalDataSource_NotFound(t *testing.T) {
	testObjectNotFound(t, "opnsense_postfix_sender_canonical")
}
