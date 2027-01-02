package freeradius_test

import "testing"

func TestAccFreeradiusRealmResource(t *testing.T) {
	freeradiusPreCheck(t)
	testAccObject(t, "realm", "",
		map[string]string{"": `
  enabled     = false
  name        = "tfacc.example.com"
  auth_pool   = "tfacc-pool"
  acct_pool   = "tfacc-pool"
  strip_realm = false`,
			"enabled": "false", "auth_pool": "tfacc-pool", "acct_pool": "tfacc-pool", "strip_realm": "false"},
		map[string]string{"": `
  name = "tfacc-2.example.com"`,
			"enabled": "true", "name": "tfacc-2.example.com", "auth_pool": "", "acct_pool": "", "strip_realm": "true"},
	)
}
