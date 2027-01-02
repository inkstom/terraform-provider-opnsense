package telegraf_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Telegraf stays disabled here (opnsense_telegraf_output's test starts it);
// the last step puts the test VM's plugin defaults back.
func TestAccTelegrafSettingsResource(t *testing.T) {
	telegrafPreCheck(t)
	restore := acctest.SnapshotSettings(t, "telegraf/general/get", "telegraf/general/set", "telegraf/service/reconfigure")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableTelegraf),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_telegraf_settings" "test" {}`,
				ResourceName:       "opnsense_telegraf_settings.test",
				ImportState:        true,
				ImportStateId:      "telegraf_settings",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_telegraf_settings" "test" {
  enabled             = false
  run_as_root         = true
  interval            = 30
  round_interval      = false
  metric_batch_size   = 500
  metric_buffer_limit = 5000
  collection_jitter   = 2
  flush_interval      = 30
  flush_jitter        = 3
  hostname            = "tfacc"
  omit_hostname       = true
  quiet               = false
  debug               = true
}

data "opnsense_telegraf_settings" "test" {
  depends_on = [opnsense_telegraf_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "run_as_root", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "interval", "30"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "round_interval", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "metric_batch_size", "500"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "metric_buffer_limit", "5000"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "collection_jitter", "2"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "flush_interval", "30"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "flush_jitter", "3"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "hostname", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "omit_hostname", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "quiet", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "debug", "true"),
					acctest.DataSourcePairs("opnsense_telegraf_settings"),
					testAccCheckTelegrafStatus("disabled"),
				),
			},
			{
				Config: `
resource "opnsense_telegraf_settings" "test" {
  enabled             = false
  run_as_root         = false
  interval            = 10
  round_interval      = true
  metric_batch_size   = 1000
  metric_buffer_limit = 10000
  collection_jitter   = 0
  flush_interval      = 10
  flush_jitter        = 0
  hostname            = ""
  omit_hostname       = false
  quiet               = true
  debug               = false
}

data "opnsense_telegraf_settings" "test" {
  depends_on = [opnsense_telegraf_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "run_as_root", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "interval", "10"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "round_interval", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_settings.test", "metric_batch_size", "1000"),
					acctest.DataSourcePairs("opnsense_telegraf_settings"),
				),
			},
		},
	})
}

func TestAccTelegrafSettingsResource_CreateBlocked(t *testing.T) {
	telegrafPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_telegraf_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
