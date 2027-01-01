package firewall_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// dsCovPairs pairs id, attrs and every attribute in the data source's state
// (which covers set elements) with the resource.
func dsCovPairs(typ string, attrs ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		d := "data." + typ + ".test"
		ds, ok := s.RootModule().Resources[d]
		if !ok {
			return fmt.Errorf("%s not found in state", d)
		}
		keys := append([]string{"id"}, attrs...)
		for k := range ds.Primary.Attributes {
			if k != "%" {
				keys = append(keys, k)
			}
		}
		var checks []resource.TestCheckFunc
		for _, k := range keys {
			checks = append(checks, resource.TestCheckResourceAttrPair(d, k, typ+".test", k))
		}
		return resource.ComposeAggregateTestCheckFunc(checks...)(s)
	}
}

func TestAccFirewallGroupDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `
resource "opnsense_firewall_group" "test" {
  name        = "tfaccdsgrp"
  members     = ["wan", "lo0"]
  no_group    = true
  sequence    = 7
  description = "tf acc ds"
}

data "opnsense_firewall_group" "test" {
  id = opnsense_firewall_group.test.id
}
`,
			Check: dsCovPairs("opnsense_firewall_group", "name", "members.#", "no_group", "sequence", "description"),
		}},
	})
}

func TestAccFirewallNptDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `
resource "opnsense_firewall_category" "test" {
  name = "tf-acc-ds-npt"
}

resource "opnsense_firewall_nat_npt" "test" {
  enabled         = false
  log             = true
  sequence        = 11
  interface       = "wan"
  internal_prefix = "fd00:2::/64"
  external_prefix = "2001:db8:3::/64"
  categories      = [opnsense_firewall_category.test.id]
  description     = "tf acc ds"
}

data "opnsense_firewall_nat_npt" "test" {
  id = opnsense_firewall_nat_npt.test.id
}
`,
			Check: dsCovPairs("opnsense_firewall_nat_npt", "enabled", "log", "sequence", "interface", "internal_prefix",
				"external_prefix", "track_interface", "categories.#", "description"),
		}},
	})
}

func TestAccFirewallAliasDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `
resource "opnsense_firewall_category" "test" {
  name = "tf-acc-ds-alias"
}

resource "opnsense_firewall_alias" "test" {
  name        = "tfacc_ds_alias"
  type        = "urltable"
  content     = ["http://127.0.0.1:1/list.txt"]
  update_freq = 1
  auth_type   = "Basic"
  username    = "tfacc_user"
  password    = "tfacc_secret"
  stats       = true
  categories  = [opnsense_firewall_category.test.id]
  description = "tf acc ds"
}

data "opnsense_firewall_alias" "test" {
  id = opnsense_firewall_alias.test.id
}
`,
			Check: dsCovPairs("opnsense_firewall_alias", "enabled", "name", "type", "ip_protocol.#", "interface", "content.#",
				"categories.#", "update_freq", "path_expression", "auth_type", "username", "password", "expire", "stats", "description"),
		}},
	})
}

func TestAccFirewallFilterDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `
resource "opnsense_firewall_category" "test" {
  name = "tf-acc-ds-filter"
}

resource "opnsense_firewall_filter" "test" {
  enabled     = false
  sequence    = 12
  description = "tf acc ds"
  categories  = [opnsense_firewall_category.test.id]
  interface = {
    interface = ["wan"]
  }
  filter = {
    action      = "pass"
    direction   = "in"
    ip_protocol = "inet6"
    protocol    = "IPV6-ICMP"
    icmp6_type  = ["echoreq"]
    log         = true
    source = {
      net = "2001:db8::/64"
    }
    destination = {
      net    = "2001:db8:1::/64"
      invert = true
    }
  }
  stateful_firewall = {
    udp_first_timeout = 30
  }
  internal_tagging = {
    set_local = "tfacc"
  }
}

data "opnsense_firewall_filter" "test" {
  id = opnsense_firewall_filter.test.id
}
`,
			Check: dsCovPairs("opnsense_firewall_filter", "enabled", "sequence", "description", "categories.#", "note",
				"interface.interface.#", "filter.icmp6_type.#", "filter.destination.invert", "stateful_firewall.udp_first_timeout",
				"rate_limiting.packets", "internal_tagging.set_local"),
		}},
	})
}

func TestAccFirewallNatOneToOneDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `
resource "opnsense_firewall_category" "test" {
  name = "tf-acc-ds-1to1"
}

resource "opnsense_firewall_nat_one_to_one" "test" {
  enabled        = false
  log            = true
  sequence       = 13
  type           = "nat"
  external_net   = "198.51.100.41/32"
  nat_reflection = "disable"
  categories     = [opnsense_firewall_category.test.id]
  description    = "tf acc ds"
  source = {
    net    = "192.0.2.41/32"
    invert = true
  }
  destination = {
    net = "203.0.113.0/24"
  }
}

data "opnsense_firewall_nat_one_to_one" "test" {
  id = opnsense_firewall_nat_one_to_one.test.id
}
`,
			Check: dsCovPairs("opnsense_firewall_nat_one_to_one", "enabled", "log", "sequence", "interface", "type",
				"source.net", "source.invert", "destination.net", "destination.invert", "external_net", "nat_reflection",
				"categories.#", "description", "note"),
		}},
	})
}

func TestAccFirewallDataSources_NotFound(t *testing.T) {
	for _, typ := range []string{"opnsense_firewall_group", "opnsense_firewall_nat_npt", "opnsense_firewall_alias", "opnsense_firewall_filter",
		"opnsense_firewall_nat_one_to_one"} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { acctest.AccPreCheck(t) },
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      `data "` + typ + `" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
					ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
				}},
			})
		})
	}
}
