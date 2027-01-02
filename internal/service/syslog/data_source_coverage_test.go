package syslog_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM keeps 31 days of logs; the last step puts that back.
func TestAccSyslogSettingsDataSource(t *testing.T) {
	config := func(body string) string {
		return `
resource "opnsense_syslog_settings" "test" {
  ` + body + `
}

data "opnsense_syslog_settings" "test" {
  depends_on = [opnsense_syslog_settings.test]
}
`
	}
	pairs := acctest.DataSourcePairs("opnsense_syslog_settings", "enabled", "log_local", "max_file_size", "max_preserve")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_syslog_settings" "test" {}`,
				ResourceName:       "opnsense_syslog_settings.test",
				ImportState:        true,
				ImportStateId:      "syslog_settings",
				ImportStatePersist: true,
			},
			{Config: config(`max_preserve = 20`), Check: pairs},
			{Config: config(`max_preserve = 31`), Check: pairs},
		},
	})
}
