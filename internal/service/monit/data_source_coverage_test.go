package monit_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM has Monit disabled, polling every 120s and mailing via
// 127.0.0.1:25; the last step puts that back.
func TestAccMonitSettingsDataSource(t *testing.T) {
	config := func(body string) string {
		return `
resource "opnsense_monit_settings" "test" {
  ` + body + `
}

data "opnsense_monit_settings" "test" {
  depends_on = [opnsense_monit_settings.test]
}
`
	}
	pairs := acctest.DataSourcePairs("opnsense_monit_settings", "enabled", "event_queue_path", "event_queue_slots", "httpd_allow.#", "httpd_enabled", "httpd_port", "httpd_username", "interval", "log_file", "mail_port", "mail_servers.#", "mail_ssl", "mail_ssl_verify", "mail_ssl_version", "mail_username", "mmonit_register_credentials", "mmonit_timeout", "mmonit_url", "start_delay", "state_file")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_monit_settings" "test" {}`,
				ResourceName:       "opnsense_monit_settings.test",
				ImportState:        true,
				ImportStateId:      "monit_settings",
				ImportStatePersist: true,
			},
			{Config: config(`interval     = 90
  mail_servers = ["192.0.2.25", "192.0.2.26"]
  mail_port    = 587`), Check: pairs},
			{Config: config(`interval     = 120
  mail_servers = ["127.0.0.1"]
  mail_port    = 25`), Check: pairs},
		},
	})
}
