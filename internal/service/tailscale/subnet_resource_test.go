package tailscale_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Tailscale stays disabled, so a subnet has no live effect to check beyond the
// read-back and the reconfigure the client runs after each write.
func TestAccTailscaleSubnetResource(t *testing.T) {
	tailscalePreCheck(t)

	const r = "opnsense_tailscale_subnet.test"
	const ds = `
data "opnsense_tailscale_subnet" "test" {
  id = opnsense_tailscale_subnet.test.id
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "opnsense_tailscale_subnet" "test" {
  subnet      = "192.0.2.0/24"
  description = "tfacc-tailscale-subnet"
}
` + ds,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(r, "id"),
					resource.TestCheckResourceAttr(r, "subnet", "192.0.2.0/24"),
					resource.TestCheckResourceAttr(r, "description", "tfacc-tailscale-subnet"),
					acctest.DataSourcePairs("opnsense_tailscale_subnet"),
				),
			},
			{
				ResourceName:      r,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// description omitted: it must read back as "" with no diff.
				Config: `
resource "opnsense_tailscale_subnet" "test" {
  subnet = "2001:db8:42::/48"
}
` + ds,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "subnet", "2001:db8:42::/48"),
					resource.TestCheckResourceAttr(r, "description", ""),
					acctest.DataSourcePairs("opnsense_tailscale_subnet"),
				),
			},
		},
	})
}

func TestAccTailscaleSubnetDataSource_NotFound(t *testing.T) {
	tailscalePreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `data "opnsense_tailscale_subnet" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
			ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
		}},
	})
}
