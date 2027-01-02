package freeradius_test

import "testing"

func TestAccFreeradiusDhcpLeaseResource(t *testing.T) {
	freeradiusPreCheck(t)
	testAccObject(t, "dhcp_lease", "",
		map[string]string{"": `
  enabled     = false
  mac_address = "02:00:00:00:00:01"
  ip_address  = "192.0.2.40"`,
			"enabled": "false", "mac_address": "02:00:00:00:00:01", "ip_address": "192.0.2.40"},
		map[string]string{"": `
  mac_address = "02:00:00:00:00:02"
  ip_address  = "192.0.2.41"`,
			"enabled": "true", "mac_address": "02:00:00:00:00:02", "ip_address": "192.0.2.41"},
	)
}
