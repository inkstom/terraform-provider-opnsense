package freeradius_test

import "testing"

func TestAccFreeradiusLdapGroupResource(t *testing.T) {
	freeradiusPreCheck(t)
	testAccObject(t, "ldap_group", "",
		map[string]string{"": `
  enabled  = false
  group_dn = "cn=tfacc,ou=groups,dc=example,dc=com"
  vlan     = 40`,
			"enabled": "false", "group_dn": "cn=tfacc,ou=groups,dc=example,dc=com", "vlan": "40"},
		map[string]string{"": `
  group_dn = "cn=tfacc-2,ou=groups,dc=example,dc=com"`,
			"enabled": "true", "group_dn": "cn=tfacc-2,ou=groups,dc=example,dc=com", "vlan": "-1"},
	)
}
