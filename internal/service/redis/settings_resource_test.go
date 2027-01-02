package redis_test

import (
	"fmt"
	"net/http"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func redisPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-redis", "/api/redis/settings/get")
}

func testAccCheckRedisStatus(want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var res map[string]any
		err := acctest.API(http.MethodGet, "redis/service/status", nil, &res)
		if err != nil {
			return err
		}
		if res["status"] != want {
			return fmt.Errorf("redis status is %v, want %s", res["status"], want)
		}
		return nil
	}
}

// testAccDisableRedis switches Redis off: destroying the singleton only drops
// it from state, so a failed step would otherwise leave Redis running.
func testAccDisableRedis(*terraform.State) error {
	body := map[string]any{"redis": map[string]any{"general": map[string]string{"enabled": "0"}}}
	if err := acctest.API(http.MethodPost, "redis/settings/set", body, nil); err != nil {
		return err
	}
	err := acctest.API(http.MethodPost, "redis/service/reconfigure", map[string]any{}, nil)
	return err
}

// The test VM has Redis disabled with the plugin's defaults; the last step
// puts those back. The middle step starts Redis to prove the settings render
// into a configuration it accepts.
func TestAccRedisSettingsResource(t *testing.T) {
	redisPreCheck(t)
	restore := acctest.SnapshotSettings(t, "redis/settings/get", "redis/settings/set", "redis/service/reconfigure")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableRedis),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_redis_settings" "test" {}`,
				ResourceName:       "opnsense_redis_settings.test",
				ImportState:        true,
				ImportStateId:      "redis_settings",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_redis_settings" "test" {
  enabled             = true
  listen_interfaces   = ["wan"]
  port                = 16379
  log_level           = "notice"
  syslog_enabled      = true
  syslog_facility     = "LOCAL3"
  databases           = 8
  password            = "tf-acc-redis-password"
  disable_commands    = ["DEBUG", "FLUSHALL"]
  max_clients         = 500
  max_memory          = 67108864
  max_memory_policy   = "allkeys-lru"
  max_memory_samples  = 7
  slowlog_slower_than = 20000
  slowlog_max_len     = 256
}

data "opnsense_redis_settings" "test" {
  depends_on = [opnsense_redis_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "listen_interfaces.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_redis_settings.test", "listen_interfaces.*", "wan"),
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "port", "16379"),
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "log_level", "notice"),
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "syslog_facility", "LOCAL3"),
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "password", "tf-acc-redis-password"),
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "disable_commands.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_redis_settings.test", "disable_commands.*", "FLUSHALL"),
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "max_memory", "67108864"),
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "max_memory_policy", "allkeys-lru"),
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "slowlog_max_len", "256"),
					// Unset attributes keep the firewall's value.
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "protected_mode", "true"),
					testAccRedisSettingsDataSourcePair(),
					testAccCheckRedisStatus("running"),
				),
			},
			{
				Config: `
resource "opnsense_redis_settings" "test" {
  enabled             = false
  listen_interfaces   = []
  port                = 6379
  log_level           = "warning"
  syslog_enabled      = false
  syslog_facility     = "LOCAL0"
  databases           = 16
  password            = ""
  disable_commands    = []
  max_clients         = 10000
  max_memory          = -1
  max_memory_policy   = "noeviction"
  max_memory_samples  = 5
  slowlog_slower_than = 10000
  slowlog_max_len     = 128
}

data "opnsense_redis_settings" "test" {
  depends_on = [opnsense_redis_settings.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "listen_interfaces.#", "0"),
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "password", ""),
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "disable_commands.#", "0"),
					resource.TestCheckResourceAttr("opnsense_redis_settings.test", "max_memory", "-1"),
					testAccRedisSettingsDataSourcePair(),
					testAccCheckRedisStatus("disabled"),
				),
			},
		},
	})
}

func TestAccRedisSettingsResource_CreateBlocked(t *testing.T) {
	redisPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_redis_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccRedisSettingsDataSourcePair() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range []string{"enabled", "listen_interfaces.#", "protected_mode", "port", "log_level", "syslog_enabled", "syslog_facility",
		"databases", "password", "disable_commands.#", "max_clients", "max_memory", "max_memory_policy", "max_memory_samples",
		"slowlog_slower_than", "slowlog_max_len", "id"} {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_redis_settings.test", a, "opnsense_redis_settings.test", a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}
