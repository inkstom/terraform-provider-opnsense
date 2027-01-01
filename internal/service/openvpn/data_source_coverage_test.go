package openvpn_test

import (
	"fmt"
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

func TestAccOpenvpnInstanceDataSource(t *testing.T) {
	config := func(description string) string {
		return testAccInstanceResourceConfig(7002, description, "10.99.96.0/24", 11953, `verb = 4
  remote_cert_tls = true
  dns_servers     = ["192.0.2.53"]`) + `
data "opnsense_openvpn_instance" "test" {
  id         = opnsense_openvpn_instance.test.id
  depends_on = [opnsense_openvpn_instance.test]
}
`
	}
	pairs := dsCovPairs("opnsense_openvpn_instance", "enabled", "role", "vpn_id", "description", "port", "server", "verb", "dns_servers.#", "auth_mode.#", "remote_cert_tls")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("tfacc-ds-instance"), Check: pairs},
			{Config: config("tfacc-ds-instance-upd"), Check: pairs},
		},
	})
}
