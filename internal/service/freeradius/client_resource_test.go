package freeradius_test

import "testing"

func TestAccFreeradiusClientResource(t *testing.T) {
	freeradiusPreCheck(t)
	testAccObject(t, "client", "",
		map[string]string{"": `
  enabled                       = false
  name                          = "tfacc-client"
  secret                        = "tfacc-secret"
  ip_address                    = "192.0.2.0/24"
  require_message_authenticator = true`,
			"enabled": "false", "name": "tfacc-client", "secret": "tfacc-secret", "ip_address": "192.0.2.0/24",
			"require_message_authenticator": "true"},
		map[string]string{"": `
  name   = "tfacc-client-2"
  secret = "tfacc-secret-2"`,
			"enabled": "true", "name": "tfacc-client-2", "secret": "tfacc-secret-2", "ip_address": "",
			"require_message_authenticator": "false"},
	)
}
