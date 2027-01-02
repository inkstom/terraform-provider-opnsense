package nginx_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// defaultBots is the plugin's default bot user agent list (the test VM's value).
var defaultBots = []string{"Python-urllib", "Nmap", "python-requests", "libwww-perl", "MJ12bot", "Jorgee", "fasthttp",
	"libwww", "Telesphoreo", "A6-Indexer", "ltx71", "okhttp", "ZmEu", "sqlmap", "LMAO/2.0", "l9explore", "l9tcpid",
	"Masscan", "zgrab", "Ronin/2.0", "Hakai/2.0", `Indy\sLibrary`, `^Mozilla/[\d\.]+$`, `Morfeus\sFucking\sScanner`,
	`MSIE\s[0-6]\.\d+`}

func testAccNginxSettingsConfig(body string) string {
	return `
resource "opnsense_nginx_settings" "test" {
` + body + `
}

data "opnsense_nginx_settings" "test" {
  depends_on = [opnsense_nginx_settings.test]
}
`
}

// Sets every attribute except enabled (the reverse proxy test covers it),
// then puts back the plugin defaults, which are the test VM's values.
func TestAccNginxSettingsResource(t *testing.T) {
	nginxPreCheck(t)
	restore := acctest.SnapshotSettings(t, "nginx/settings/get", "nginx/settings/set", "nginx/service/reconfigure")

	bots, err := json.Marshal(defaultBots)
	if err != nil {
		t.Fatal(err)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableNginx),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_nginx_settings" "test" {}`,
				ResourceName:       "opnsense_nginx_settings.test",
				ImportState:        true,
				ImportStateId:      "nginx_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccNginxSettingsConfig(`
  autoblock_ttl                 = 60
  webgui_limit_networks         = true
  worker_processes              = 2
  worker_connections            = 2048
  sendfile                      = true
  keepalive_timeout             = 65
  reset_timed_out               = true
  default_type                  = "application/octet-stream"
  server_names_hash_bucket_size = 128
  server_names_hash_max_size    = 1024
  variables_hash_bucket_size    = 128
  variables_hash_max_size       = 2048
  autoblock_response            = "444"
  log_banned_requests           = true
  bot_user_agents               = ["Nmap", "sqlmap"]
  headers_more                  = true`),
				Check: resource.ComposeAggregateTestCheckFunc(
					acctest.DataSourcePairs("opnsense_nginx_settings"),
					resource.TestCheckResourceAttr("opnsense_nginx_settings.test", "worker_connections", "2048"),
					resource.TestCheckResourceAttr("opnsense_nginx_settings.test", "autoblock_response", "444"),
					resource.TestCheckResourceAttr("opnsense_nginx_settings.test", "bot_user_agents.#", "2"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr("opnsense_nginx_settings.test", "enabled", "false"),
					testAccCheckNginxConfig(
						"worker_processes 2;",
						"worker_connections 2048;",
						"keepalive_timeout 65;",
						"default_type application/octet-stream;",
						"server_names_hash_bucket_size 128;",
						"variables_hash_max_size 2048;",
					),
				),
			},
			{
				Config: testAccNginxSettingsConfig(fmt.Sprintf(`
  autoblock_ttl                 = 4320
  webgui_limit_networks         = false
  worker_processes              = 1
  worker_connections            = 1024
  sendfile                      = false
  keepalive_timeout             = -1
  reset_timed_out               = false
  default_type                  = ""
  server_names_hash_bucket_size = -1
  server_names_hash_max_size    = -1
  variables_hash_bucket_size    = -1
  variables_hash_max_size       = -1
  autoblock_response            = "403"
  log_banned_requests           = false
  bot_user_agents               = %s
  headers_more                  = false`, bots)),
				Check: resource.ComposeAggregateTestCheckFunc(
					acctest.DataSourcePairs("opnsense_nginx_settings"),
					resource.TestCheckResourceAttr("opnsense_nginx_settings.test", "keepalive_timeout", "-1"),
					resource.TestCheckResourceAttr("opnsense_nginx_settings.test", "bot_user_agents.#", fmt.Sprint(len(defaultBots))),
					testAccCheckNginxConfig("worker_connections 1024;"),
				),
			},
		},
	})
}

func TestAccNginxSettingsResource_CreateBlocked(t *testing.T) {
	nginxPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_nginx_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
