package haproxy_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccHAProxyResolver(t *testing.T) {
	haproxyPreCheck(t)
	const typ = "opnsense_haproxy_resolver"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckHAProxyConfig(true, `^# Resolver: tfacc-`),
		Steps: []resource.TestStep{
			{
				Config: withDataSource(typ, `
  name = "tfacc-resolver"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "nameservers.#", "0"),
					resource.TestCheckResourceAttr(typ+".test", "resolve_retries", "3"),
					resource.TestCheckResourceAttr(typ+".test", "timeout_resolve", "1s"),
					resource.TestCheckResourceAttr(typ+".test", "accepted_payload_size", "-1"),
					resource.TestCheckResourceAttr(typ+".test", "hold_valid", ""),
					testAccCheckHAProxyDataSource(typ+".test"),
					testAccCheckHAProxyConfig(false, `^# Resolver: tfacc-resolver$`, `^ resolve_retries 3$`, `^ timeout resolve 1s$`),
				),
			},
			{ResourceName: typ + ".test", ImportState: true, ImportStateVerify: true},
			{
				Config: withDataSource(typ, `
  name                  = "tfacc-resolver2"
  description           = "tfacc test"
  nameservers           = ["192.0.2.53:53", "tcp@192.0.2.54:53"]
  parse_resolv_conf     = true
  resolve_retries       = 5
  timeout_resolve       = "2s"
  timeout_retry         = "3s"
  accepted_payload_size = 8192
  hold_valid            = "10s"
  hold_obsolete         = "30s"
  hold_refused          = "31s"
  hold_nx               = "32s"
  hold_timeout          = "33s"
  hold_other            = "34s"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "nameservers.#", "2"),
					resource.TestCheckTypeSetElemAttr(typ+".test", "nameservers.*", "tcp@192.0.2.54:53"),
					testAccCheckHAProxyDataSource(typ+".test"),
					testAccCheckHAProxyConfig(false, `^# Resolver: tfacc-resolver2$`, `^ nameserver tcp_192.0.2.54:53 tcp@192.0.2.54:53$`,
						`^ parse-resolv-conf$`, `^ accepted_payload_size 8192$`, `^ hold nx 32s$`, `^ hold other 34s$`),
				),
			},
		},
	})
}
