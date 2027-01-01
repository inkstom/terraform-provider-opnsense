package wol_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func wolPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-wol", "/api/wol/wol/get")
}

// testAccWolHostDataSourcePair pairs every attribute in the data source's
// state with the resource.
func testAccWolHostDataSourcePair(s *terraform.State) error {
	ds, ok := s.RootModule().Resources["data.opnsense_wol_host.test"]
	if !ok {
		return fmt.Errorf("data.opnsense_wol_host.test not found in state")
	}
	var checks []resource.TestCheckFunc
	for k := range ds.Primary.Attributes {
		if k != "%" {
			checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_wol_host.test", k, "opnsense_wol_host.test", k))
		}
	}
	if len(checks) < 4 {
		return fmt.Errorf("data source state has only %d attributes", len(checks))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)(s)
}

func testAccWolHostConfig(body string) string {
	return `
resource "opnsense_wol_host" "test" {
  interface = "wan"
` + body + `
}

data "opnsense_wol_host" "test" {
  id = opnsense_wol_host.test.id
}
`
}

// Wake-on-LAN has no service, so the read-back is the only effect to check.
func TestAccWolHostResource(t *testing.T) {
	wolPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// description omitted: it must read back as "" without a diff.
				Config: testAccWolHostConfig(`  mac = "02:00:5e:10:00:01"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_wol_host.test", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_wol_host.test", "mac", "02:00:5e:10:00:01"),
					resource.TestCheckResourceAttr("opnsense_wol_host.test", "description", ""),
					resource.TestMatchResourceAttr("opnsense_wol_host.test", "id", regexp.MustCompile(`^[0-9a-f-]{36}$`)),
					testAccWolHostDataSourcePair,
				),
			},
			{ResourceName: "opnsense_wol_host.test", ImportState: true, ImportStateVerify: true},
			{
				Config: testAccWolHostConfig(`
  mac         = "02:00:5E:10:00:02"
  description = "tfacc wol host"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_wol_host.test", "mac", "02:00:5E:10:00:02"),
					resource.TestCheckResourceAttr("opnsense_wol_host.test", "description", "tfacc wol host"),
					testAccWolHostDataSourcePair,
				),
			},
		},
	})
}

func TestAccWolHostDataSource_NotFound(t *testing.T) {
	wolPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_wol_host" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}
