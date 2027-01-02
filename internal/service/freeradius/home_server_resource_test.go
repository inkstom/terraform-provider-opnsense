package freeradius_test

import "testing"

func TestAccFreeradiusHomeServerResource(t *testing.T) {
	freeradiusPreCheck(t)
	testAccObject(t, "home_server", "",
		map[string]string{"": `
  enabled               = false
  name                  = "tfacc-hs"
  type                  = "authacct"
  address_type          = "ipv6"
  ipv4_address          = "192.0.2.50"
  ipv6_address          = "2001:db8::50"
  virtual_server        = "tfacc-vs"
  port                  = 11812
  protocol              = "tcp"
  secret                = "tfacc-hs-secret"
  source_address        = "192.0.2.1"
  response_window       = 30
  no_response_fail      = true
  zombie_period         = 60
  revive_interval       = 300
  status_check          = "request"
  check_interval        = 60
  num_answers_to_alive  = 5
  max_outstanding       = 1000
  limit_max_connections = 8
  limit_max_requests    = 100
  limit_lifetime        = 600
  limit_idle_timeout    = 60`,
			"enabled": "false", "type": "authacct", "address_type": "ipv6", "port": "11812", "protocol": "tcp",
			"secret": "tfacc-hs-secret", "no_response_fail": "true", "status_check": "request",
			"num_answers_to_alive": "5", "limit_idle_timeout": "60"},
		map[string]string{"": `
  name = "tfacc-hs-2"
  type = "auth"`,
			"enabled": "true", "type": "auth", "address_type": "ipv4", "ipv4_address": "", "port": "1812",
			"protocol": "udp", "secret": "", "response_window": "20", "no_response_fail": "false",
			"status_check": "status-server", "max_outstanding": "65536", "limit_max_connections": "16"},
	)
}
