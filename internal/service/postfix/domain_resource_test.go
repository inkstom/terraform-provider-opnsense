package postfix_test

import "testing"

func TestAccPostfixDomainResource(t *testing.T) {
	// The last step omits every optional attribute: defaults must read back without a diff.
	testObject(t, "opnsense_postfix_domain",
		objectStep{`enabled     = false
  domain      = "tfacc.example.com"
  destination = "[192.0.2.25]"`, map[string]string{"enabled": "false", "domain": "tfacc.example.com", "destination": "[192.0.2.25]"}},
		objectStep{`enabled     = true
  domain      = "tfacc.example.net"
  destination = "192.0.2.26:2525"`, map[string]string{"enabled": "true", "domain": "tfacc.example.net", "destination": "192.0.2.26:2525"}},
		objectStep{`domain = "tfacc.example.org"`, map[string]string{"enabled": "true", "domain": "tfacc.example.org", "destination": ""}},
	)
}

func TestAccPostfixDomainDataSource_NotFound(t *testing.T) {
	testObjectNotFound(t, "opnsense_postfix_domain")
}
