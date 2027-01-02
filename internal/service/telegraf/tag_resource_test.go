package telegraf_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Telegraf stays disabled, so the check is read-back plus a successful
// reconfigure; the plugin offers no API view of the rendered global tags.
func TestAccTelegrafTagResource(t *testing.T) {
	telegrafPreCheck(t)

	config := func(body string) string {
		return `
resource "opnsense_telegraf_tag" "test" {
  ` + body + `
}

data "opnsense_telegraf_tag" "test" {
  id = opnsense_telegraf_tag.test.id
}
`
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(`
  enabled = false
  name    = "tfacc"
  value   = "v1"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_telegraf_tag.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_tag.test", "name", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_telegraf_tag.test", "value", "v1"),
					acctest.DataSourcePairs("opnsense_telegraf_tag"),
				),
			},
			{
				ResourceName:      "opnsense_telegraf_tag.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Every optional attribute omitted: defaults must read back without a diff.
			{
				Config: config(`
  name  = "tfacc-2"
  value = "v2.x"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_telegraf_tag.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_tag.test", "name", "tfacc-2"),
					resource.TestCheckResourceAttr("opnsense_telegraf_tag.test", "value", "v2.x"),
					acctest.DataSourcePairs("opnsense_telegraf_tag"),
				),
			},
		},
	})
}

func TestAccTelegrafTagDataSource_NotFound(t *testing.T) {
	telegrafPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_telegraf_tag" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}
