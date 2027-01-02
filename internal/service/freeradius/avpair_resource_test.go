package freeradius_test

import "testing"

func TestAccFreeradiusAvpairResource(t *testing.T) {
	freeradiusPreCheck(t)
	testAccObject(t, "avpair", "",
		map[string]string{"": `
  enabled  = false
  name     = "Reply-Message"
  operator = "+="
  value    = "tfacc"`,
			"enabled": "false", "name": "Reply-Message", "operator": "+=", "value": "tfacc"},
		map[string]string{"": `
  name     = "Session-Timeout"
  operator = "="
  value    = "3600"`,
			"enabled": "true", "name": "Session-Timeout", "operator": "=", "value": "3600"},
	)
}
