package freeradius_test

import "testing"

func TestAccFreeradiusHomeServerPoolResource(t *testing.T) {
	freeradiusPreCheck(t)
	testAccObject(t, "home_server_pool", "",
		map[string]string{"": `
  enabled        = false
  name           = "tfacc-pool"
  type           = "load-balance"
  virtual_server = "tfacc-vs"
  home_servers   = ["tfacc-hs-a", "tfacc-hs-b"]
  fallback       = "tfacc-hs-c"`,
			"enabled": "false", "type": "load-balance", "virtual_server": "tfacc-vs", "home_servers.#": "2",
			"fallback": "tfacc-hs-c"},
		map[string]string{"": `
  name         = "tfacc-pool-2"
  home_servers = ["tfacc-hs-a"]`,
			"enabled": "true", "type": "fail-over", "virtual_server": "", "home_servers.#": "1", "fallback": ""},
	)
}
