package interfaces_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The data source reports the device name OPNsense stores (it used to report "").
func TestAccInterfacesVlanDataSource(t *testing.T) {
	config := func(description, device string) string {
		return testAccVlanResourceConfig(101, description, 3, "vtnet1", device) + `
data "opnsense_interfaces_vlan" "test" {
  id         = opnsense_interfaces_vlan.test.id
  depends_on = [opnsense_interfaces_vlan.test]
}
`
	}
	pairs := acctest.DataSourcePairs("opnsense_interfaces_vlan", "tag", "description", "priority", "parent", "device")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("tfacc-ds-vlan", "vlan0.101"), Check: pairs},
			{Config: config("tfacc-ds-vlan-upd", "vlan0.101"), Check: pairs},
		},
	})
}

func TestAccInterfacesDataSources_NotFound(t *testing.T) {
	for _, typ := range []string{
		"opnsense_interfaces_bridge", "opnsense_interfaces_gif", "opnsense_interfaces_gre",
		"opnsense_interfaces_loopback", "opnsense_interfaces_neighbor", "opnsense_interfaces_vlan",
		"opnsense_interfaces_vxlan",
	} {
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
