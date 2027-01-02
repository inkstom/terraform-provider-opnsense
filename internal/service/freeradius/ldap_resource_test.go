package freeradius_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// LDAP stays unused (ldap_enabled is off in opnsense_freeradius_settings), so
// radiusd never contacts the documentation address. The last step puts the
// plugin defaults the test VM has back.
func TestAccFreeradiusLdapResource(t *testing.T) {
	freeradiusPreCheck(t)
	restore := acctest.SnapshotSettings(t, "freeradius/ldap/get", "freeradius/ldap/set", "freeradius/service/reconfigure")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableFreeradius),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_freeradius_ldap" "test" {}`,
				ResourceName:       "opnsense_freeradius_ldap.test",
				ImportState:        true,
				ImportStateId:      "freeradius_ldap",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_freeradius_ldap" "test" {
  inner_tunnel          = true
  protocol              = "LDAP"
  server                = "192.0.2.20"
  server_port           = 389
  start_tls             = true
  bind_user             = "cn=tfacc,dc=example,dc=com"
  bind_password         = "tfacc-bind"
  base_dn               = "dc=example,dc=com"
  user_filter           = "(sAMAccountName=%%{User-Name})"
  group_filter          = "(objectClass=group)"
  group_membership_mode = "filter"
}

data "opnsense_freeradius_ldap" "test" {
  depends_on = [opnsense_freeradius_ldap.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_freeradius_ldap.test", "protocol", "LDAP"),
					resource.TestCheckResourceAttr("opnsense_freeradius_ldap.test", "server_port", "389"),
					resource.TestCheckResourceAttr("opnsense_freeradius_ldap.test", "bind_password", "tfacc-bind"),
					resource.TestCheckResourceAttr("opnsense_freeradius_ldap.test", "user_filter", "(sAMAccountName=%{User-Name})"),
					resource.TestCheckResourceAttr("opnsense_freeradius_ldap.test", "group_membership_mode", "filter"),
					acctest.DataSourcePairs("opnsense_freeradius_ldap"),
				),
			},
			{
				Config: `
resource "opnsense_freeradius_ldap" "test" {
  inner_tunnel          = false
  protocol              = "LDAPS"
  server                = ""
  server_port           = -1
  certificate           = ""
  start_tls             = false
  bind_user             = ""
  bind_password         = ""
  base_dn               = "dc=example,dc=domain,dc=com"
  user_filter           = "(uid=%%{%%{Stripped-User-Name}:-%%{User-Name}})"
  group_filter          = "(objectClass=posixGroup)"
  group_membership_mode = "attribute"
}

data "opnsense_freeradius_ldap" "test" {
  depends_on = [opnsense_freeradius_ldap.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_freeradius_ldap.test", "server_port", "-1"),
					resource.TestCheckResourceAttr("opnsense_freeradius_ldap.test", "user_filter", "(uid=%{%{Stripped-User-Name}:-%{User-Name}})"),
					acctest.DataSourcePairs("opnsense_freeradius_ldap"),
				),
			},
		},
	})
}
