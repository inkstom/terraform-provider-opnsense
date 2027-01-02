package freeradius_test

import "testing"

func TestAccFreeradiusDhcpPoolResource(t *testing.T) {
	freeradiusPreCheck(t)
	testAccObject(t, "dhcp_pool", "",
		map[string]string{"": `
  enabled     = false
  dns_servers = ["192.0.2.53", "192.0.2.54"]
  netmask     = "255.255.255.0"
  gateway     = "192.0.2.1"`,
			"enabled": "false", "dns_servers.#": "2", "netmask": "255.255.255.0", "gateway": "192.0.2.1"},
		map[string]string{"": `
  dns_servers = ["192.0.2.53"]
  netmask     = "255.255.255.128"
  gateway     = "192.0.2.2"`,
			"enabled": "true", "dns_servers.#": "1", "netmask": "255.255.255.128", "gateway": "192.0.2.2"},
	)
}
