package postfix_test

import "testing"

func TestAccPostfixHeaderCheckResource(t *testing.T) {
	// The last step omits every optional attribute: defaults must read back without a diff.
	testObject(t, "opnsense_postfix_header_check",
		objectStep{`enabled    = false
  expression = "/^Subject: tfacc/ REJECT"
  filter     = "WHILE_RECEIVING"`, map[string]string{"enabled": "false", "expression": "/^Subject: tfacc/ REJECT", "filter": "WHILE_RECEIVING"}},
		objectStep{`expression = "/^\\s*User-Agent/ IGNORE"
  filter     = "WHILE_DELIVERING"`, map[string]string{"enabled": "true", "expression": "/^\\s*User-Agent/ IGNORE", "filter": "WHILE_DELIVERING"}},
	)
}

func TestAccPostfixHeaderCheckDataSource_NotFound(t *testing.T) {
	testObjectNotFound(t, "opnsense_postfix_header_check")
}
