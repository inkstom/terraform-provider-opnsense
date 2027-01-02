resource "opnsense_freeradius_ldap_group" "staff" {
  group_dn = "cn=staff,ou=groups,dc=example,dc=com"
  vlan     = 30
}
