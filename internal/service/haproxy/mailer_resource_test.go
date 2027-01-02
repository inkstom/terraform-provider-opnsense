package haproxy_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccHAProxyMailer(t *testing.T) {
	haproxyPreCheck(t)
	const typ = "opnsense_haproxy_mailer"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckHAProxyConfig(true, `Mailer tfacc-`),
		Steps: []resource.TestStep{
			{
				Config: withDataSource(typ, `
  name         = "tfacc-mailer"
  mail_servers = ["192.0.2.25:25"]
  sender       = "haproxy@example.com"
  recipient    = "admin@example.com"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "log_level", "alert"),
					resource.TestCheckResourceAttr(typ+".test", "timeout", "30"),
					resource.TestCheckResourceAttr(typ+".test", "hostname", ""),
					testAccCheckHAProxyDataSource(typ+".test"),
					// Mailers render only once a backend links them.
					testAccCheckHAProxyConfig(false, `^# NOTE: Mailer tfacc-mailer ignored: not configured in any backend$`),
				),
			},
			{ResourceName: typ + ".test", ImportState: true, ImportStateVerify: true},
			{
				Config: withDataSource(typ, `
  enabled      = false
  name         = "tfacc-mailer2"
  description  = "tfacc test"
  mail_servers = ["192.0.2.25:25", "192.0.2.26:587"]
  sender       = "lb@example.com"
  recipient    = "ops@example.com"
  log_level    = "info"
  timeout      = 60
  hostname     = "lb.example.com"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "mail_servers.#", "2"),
					resource.TestCheckResourceAttr(typ+".test", "timeout", "60"),
					testAccCheckHAProxyDataSource(typ+".test"),
					testAccCheckHAProxyConfig(false, `^# Mailer \(DISABLED\): tfacc-mailer2$`),
				),
			},
		},
	})
}
