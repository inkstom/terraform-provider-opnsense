package haproxy_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccHAProxyCPUAffinity(t *testing.T) {
	haproxyPreCheck(t)
	const typ = "opnsense_haproxy_cpu_affinity"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckHAProxyConfig(true, `^ cpu-map `),
		Steps: []resource.TestStep{
			{
				Config: withDataSource(typ, `
  name      = "tfacc-cpu"
  thread_id = "1"
  cpu_ids   = ["0"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "true"),
					resource.TestCheckResourceAttr(typ+".test", "thread_id", "1"),
					resource.TestCheckTypeSetElemAttr(typ+".test", "cpu_ids.*", "0"),
					testAccCheckHAProxyDataSource(typ+".test"),
					testAccCheckHAProxyConfig(false, `^ cpu-map 1/1 0$`),
				),
			},
			{ResourceName: typ + ".test", ImportState: true, ImportStateVerify: true},
			{
				Config: withDataSource(typ, `
  name      = "tfacc-cpu2"
  thread_id = "all"
  cpu_ids   = ["0", "1"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "name", "tfacc-cpu2"),
					resource.TestCheckResourceAttr(typ+".test", "cpu_ids.#", "2"),
					testAccCheckHAProxyDataSource(typ+".test"),
					testAccCheckHAProxyConfig(false, `^ cpu-map 1/all 0 1$`),
				),
			},
			{
				Config: withDataSource(typ, `
  enabled   = false
  name      = "tfacc-cpu2"
  thread_id = "all"
  cpu_ids   = ["0", "1"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "false"),
					testAccCheckHAProxyDataSource(typ+".test"),
					testAccCheckHAProxyConfig(true, `^ cpu-map `),
				),
			},
		},
	})
}
