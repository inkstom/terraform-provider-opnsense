package postfix_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Postfix stays disabled, so the proof is the read-back plus a successful
// reconfigure. CheckDestroy restores the settings saved before the test.
func TestAccPostfixAntispamResource(t *testing.T) {
	postfixPreCheck(t)
	restore := acctest.SnapshotSettings(t, "postfix/antispam/get", "postfix/antispam/set", "postfix/service/reconfigure")

	const typ = "opnsense_postfix_antispam"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccCheckPostfixStatus("disabled")),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_postfix_antispam" "test" {}`,
				ResourceName:       typ + ".test",
				ImportState:        true,
				ImportStateId:      "postfix_antispam",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_postfix_antispam" "test" {
  rspamd_enabled        = true
  milter_default_action = "tempfail"
}

data "opnsense_postfix_antispam" "test" {
  depends_on = [opnsense_postfix_antispam.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "rspamd_enabled", "true"),
					resource.TestCheckResourceAttr(typ+".test", "milter_default_action", "tempfail"),
					acctest.DataSourcePairs(typ),
					testAccCheckPostfixStatus("disabled"),
				),
			},
			{
				Config: `
resource "opnsense_postfix_antispam" "test" {
  rspamd_enabled        = false
  milter_default_action = "accept"
}

data "opnsense_postfix_antispam" "test" {
  depends_on = [opnsense_postfix_antispam.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "rspamd_enabled", "false"),
					resource.TestCheckResourceAttr(typ+".test", "milter_default_action", "accept"),
					acctest.DataSourcePairs(typ),
				),
			},
		},
	})
}

func TestAccPostfixAntispamResource_CreateBlocked(t *testing.T) {
	postfixPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_postfix_antispam" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
