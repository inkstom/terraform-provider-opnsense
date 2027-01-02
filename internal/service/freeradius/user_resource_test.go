package freeradius_test

import "testing"

func TestAccFreeradiusUserResource(t *testing.T) {
	freeradiusPreCheck(t)
	avpair := `
resource "opnsense_freeradius_avpair" "test" {
  name     = "Reply-Message"
  operator = "="
  value    = "tfacc"
}
`
	testAccObject(t, "user", avpair,
		map[string]string{"": `
  enabled                = false
  username               = "tfacc-user"
  password               = "tfacc-pass1"
  password_encryption    = "Cleartext-Password"
  description            = "tfacc user"
  ip_address             = "192.0.2.30"
  subnet_mask            = "255.255.255.0"
  routes                 = ["198.51.100.0/24", "203.0.113.0/24"]
  ipv6_address           = "2001:db8::30"
  vlan                   = 30
  login_time             = "Wk0800-1800"
  simultaneous_use       = 2
  exos_vlan_untagged     = 30
  exos_vlan_tagged       = ["31", "32"]
  exos_policy            = "tfacc-policy"
  wispr_bw_min_up        = 1000
  wispr_bw_max_up        = 2000
  wispr_bw_min_down      = 3000
  wispr_bw_max_down      = 4000
  chillispot_bw_max_up   = 500
  chillispot_bw_max_down = 600
  mikrotik_vlan_id       = 30
  mikrotik_vlan_type     = 0
  max_daily_session      = 3600
  service_types          = ["2", "8"]
  avpairs                = [opnsense_freeradius_avpair.test.id]
  tunnel_password        = "tfacc-tunnel"`,
			"enabled": "false", "username": "tfacc-user", "password": "tfacc-pass1", "routes.#": "2", "vlan": "30",
			"simultaneous_use": "2", "exos_vlan_tagged.#": "2", "mikrotik_vlan_type": "0", "service_types.#": "2",
			"avpairs.#": "1", "tunnel_password": "tfacc-tunnel"},
		map[string]string{"": `
  username = "tfacc-user-2"
  password = "tfacc-pass2"`,
			"enabled": "true", "username": "tfacc-user-2", "password_encryption": "Cleartext-Password", "routes.#": "0",
			"vlan": "-1", "simultaneous_use": "-1", "mikrotik_vlan_type": "-1", "service_types.#": "0", "avpairs.#": "0",
			"tunnel_password": ""},
	)
}
