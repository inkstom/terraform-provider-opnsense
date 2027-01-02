package dnsmasq_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDnsmasqTagDomainBootDataSources(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `
resource "opnsense_dnsmasq_tag" "test" {
  tag = "tfaccdspxe"
}

resource "opnsense_dnsmasq_domain" "test" {
  domain      = "tfaccds.example.com"
  server      = "192.0.2.54"
  port        = "5353"
  sequence    = 3
  description = "tf acc ds"
}

resource "opnsense_dnsmasq_boot" "test" {
  filename       = "pxelinux.0"
  server_name    = "tfaccboot"
  server_address = "192.0.2.70"
  tags           = [opnsense_dnsmasq_tag.test.id]
  description    = "tf acc ds"
}

data "opnsense_dnsmasq_tag" "test" {
  id = opnsense_dnsmasq_tag.test.id
}

data "opnsense_dnsmasq_domain" "test" {
  id = opnsense_dnsmasq_domain.test.id
}

data "opnsense_dnsmasq_boot" "test" {
  id = opnsense_dnsmasq_boot.test.id
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				acctest.DataSourcePairs("opnsense_dnsmasq_tag", "tag"),
				acctest.DataSourcePairs("opnsense_dnsmasq_domain", "domain", "server", "port", "source_ip", "firewall_alias", "sequence", "description"),
				acctest.DataSourcePairs("opnsense_dnsmasq_boot", "filename", "server_name", "server_address", "interface", "tags.#", "description"),
			),
		}},
	})
}
