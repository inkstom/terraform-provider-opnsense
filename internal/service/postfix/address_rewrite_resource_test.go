package postfix_test

import "testing"

func TestAccPostfixAddressRewriteResource(t *testing.T) {
	// The last step omits every optional attribute: defaults must read back without a diff.
	testObject(t, "opnsense_postfix_address_rewrite",
		objectStep{`enabled = false
  from    = "alias@tfacc.example.com"
  to      = ["user@tfacc.example.com"]`, map[string]string{"enabled": "false", "from": "alias@tfacc.example.com", "to.#": "1"}},
		objectStep{`from = "team@tfacc.example.com"
  to   = ["a@tfacc.example.com", "b@tfacc.example.com"]`, map[string]string{"enabled": "true", "from": "team@tfacc.example.com", "to.#": "2"}},
	)
}

func TestAccPostfixAddressRewriteDataSource_NotFound(t *testing.T) {
	testObjectNotFound(t, "opnsense_postfix_address_rewrite")
}
