package telegraf_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The middle step starts Telegraf with only the Prometheus output enabled (on
// a high port), to prove the outputs render into a configuration Telegraf
// accepts; every other output is configured but left off so nothing dials
// out. The last step puts the test VM's plugin defaults back and stops it.
func TestAccTelegrafOutputResource(t *testing.T) {
	telegrafPreCheck(t)
	restore := acctest.SnapshotSettings(t, "telegraf/output/get", "telegraf/output/set", "telegraf/service/reconfigure")

	config := func(enabled bool, body string) string {
		on := "false"
		if enabled {
			on = "true"
		}
		return `
resource "opnsense_telegraf_settings" "test" {
  enabled = ` + on + `
}

resource "opnsense_telegraf_output" "test" {
` + body + `
}

data "opnsense_telegraf_output" "test" {
  depends_on = [opnsense_telegraf_output.test]
}
`
	}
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
resource "opnsense_telegraf_settings" "test" {}

resource "opnsense_telegraf_output" "test" {}
`,
				ResourceName:       "opnsense_telegraf_output.test",
				ImportState:        true,
				ImportStateId:      "telegraf_output",
				ImportStatePersist: true,
			},
			{
				Config: config(true, `
  influx_enabled                     = false
  influx_url                         = "http://192.0.2.10:8086"
  influx_database                    = "tfacc"
  influx_timeout                     = 10
  influx_name_prefix                 = "tfacc_"
  influx_username                    = "tfacc"
  influx_password                    = "tfacc-influx-secret"
  influx_insecure_skip_verify        = true
  graphite_enabled                   = false
  graphite_server                    = "192.0.2.11:2003"
  graphite_prefix                    = "tfacc"
  graphite_template                  = "host.measurement.tags.field"
  graphite_tls                       = false
  graphite_tls_verify                = true
  graphite_tag_support               = true
  graylog_enabled                    = false
  graylog_server                     = "192.0.2.12:12201"
  elastic_enabled                    = false
  elastic_url                        = "http://192.0.2.13:9200"
  elastic_username                   = "tfacc"
  elastic_password                   = "tfacc-elastic-secret"
  elastic_timeout                    = 10
  elastic_index_name                 = "tfacc-%Y"
  prometheus_enabled                 = true
  prometheus_port                    = 19273
  prometheus_exclude                 = ["gocollector", "process"]
  prometheus_string_as_label         = false
  influx_v2_enabled                  = false
  influx_v2_url                      = "http://192.0.2.14:8086"
  influx_v2_token                    = "tfacc-influx-v2-token"
  influx_v2_organization             = "tfacc"
  influx_v2_bucket                   = "tfacc"
  influx_v2_insecure_skip_verify     = true
  influx_v2_timeout                  = 10
  datadog_enabled                    = false
  datadog_url                        = "https://192.0.2.15/api/v1/series"
  datadog_api_key                    = "tfacc-datadog-key"
  mqtt_enabled                       = false
  mqtt_topic_prefix                  = "tfacc"
  mqtt_topic                         = "tfacc/{{.Hostname}}"
  mqtt_servers                       = ["tcp://192.0.2.16:1883"]
  mqtt_insecure_skip_verify          = true
  mqtt_client_id                     = "tfacc"
  mqtt_qos                           = 1
  mqtt_retain                        = true
  mqtt_timeout                       = 10
  mqtt_username                      = "tfacc"
  mqtt_password                      = "tfacc-mqtt-secret"
  mqtt_layout                        = "batch"
  mqtt_data_format                   = "json"
  opentelemetry_enabled              = false
  opentelemetry_server               = "192.0.2.17:4317"
  opentelemetry_insecure_skip_verify = true
  opentelemetry_timeout              = 10
  opentelemetry_compression          = "none"
  opentelemetry_header_name          = "Authorization"
  opentelemetry_header_value         = "Bearer tfacc-token"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_url", "http://192.0.2.10:8086"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_database", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_timeout", "10"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_name_prefix", "tfacc_"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_username", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_password", "tfacc-influx-secret"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_insecure_skip_verify", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "graphite_enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "graphite_server", "192.0.2.11:2003"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "graphite_prefix", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "graphite_template", "host.measurement.tags.field"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "graphite_tls", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "graphite_tls_verify", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "graphite_tag_support", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "graylog_enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "graylog_server", "192.0.2.12:12201"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "elastic_enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "elastic_url", "http://192.0.2.13:9200"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "elastic_username", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "elastic_password", "tfacc-elastic-secret"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "elastic_timeout", "10"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "elastic_index_name", "tfacc-%Y"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "prometheus_enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "prometheus_port", "19273"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "prometheus_exclude.#", "2"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "prometheus_string_as_label", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_v2_enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_v2_url", "http://192.0.2.14:8086"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_v2_token", "tfacc-influx-v2-token"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_v2_organization", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_v2_bucket", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_v2_insecure_skip_verify", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_v2_timeout", "10"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "datadog_enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "datadog_url", "https://192.0.2.15/api/v1/series"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "datadog_api_key", "tfacc-datadog-key"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_topic_prefix", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_topic", "tfacc/{{.Hostname}}"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_servers.#", "1"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_insecure_skip_verify", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_client_id", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_qos", "1"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_retain", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_timeout", "10"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_username", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_password", "tfacc-mqtt-secret"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_layout", "batch"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_data_format", "json"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "opentelemetry_enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "opentelemetry_server", "192.0.2.17:4317"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "opentelemetry_insecure_skip_verify", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "opentelemetry_timeout", "10"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "opentelemetry_compression", "none"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "opentelemetry_header_name", "Authorization"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "opentelemetry_header_value", "Bearer tfacc-token"),
					acctest.DataSourcePairs("opnsense_telegraf_output"),
					testAccCheckTelegrafStatus("running"),
				),
			},
			{
				Config: config(false, `
  influx_enabled                     = false
  influx_url                         = ""
  influx_database                    = ""
  influx_timeout                     = 5
  influx_name_prefix                 = ""
  influx_username                    = ""
  influx_password                    = ""
  influx_insecure_skip_verify        = false
  graphite_enabled                   = false
  graphite_server                    = ""
  graphite_prefix                    = ""
  graphite_template                  = ""
  graphite_tls                       = true
  graphite_tls_verify                = false
  graphite_tag_support               = false
  graylog_enabled                    = false
  graylog_server                     = ""
  elastic_enabled                    = false
  elastic_url                        = ""
  elastic_username                   = ""
  elastic_password                   = ""
  elastic_timeout                    = 5
  elastic_index_name                 = "telegraf-%Y.%m.%d"
  prometheus_enabled                 = false
  prometheus_port                    = 9273
  prometheus_exclude                 = []
  prometheus_string_as_label         = true
  influx_v2_enabled                  = false
  influx_v2_url                      = ""
  influx_v2_token                    = ""
  influx_v2_organization             = ""
  influx_v2_bucket                   = ""
  influx_v2_insecure_skip_verify     = false
  influx_v2_timeout                  = 5
  datadog_enabled                    = false
  datadog_url                        = ""
  datadog_api_key                    = ""
  mqtt_enabled                       = false
  mqtt_topic_prefix                  = ""
  mqtt_topic                         = ""
  mqtt_servers                       = []
  mqtt_insecure_skip_verify          = false
  mqtt_client_id                     = ""
  mqtt_qos                           = 2
  mqtt_retain                        = false
  mqtt_timeout                       = 5
  mqtt_username                      = ""
  mqtt_password                      = ""
  mqtt_layout                        = "non-batch"
  mqtt_data_format                   = "influx"
  opentelemetry_enabled              = false
  opentelemetry_server               = ""
  opentelemetry_insecure_skip_verify = false
  opentelemetry_timeout              = 5
  opentelemetry_compression          = "gzip"
  opentelemetry_header_name          = ""
  opentelemetry_header_value         = ""`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "influx_password", ""),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "graphite_tls", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "elastic_index_name", "telegraf-%Y.%m.%d"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "prometheus_enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "prometheus_port", "9273"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "prometheus_exclude.#", "0"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_qos", "2"),
					resource.TestCheckResourceAttr("opnsense_telegraf_output.test", "mqtt_layout", "non-batch"),
					acctest.DataSourcePairs("opnsense_telegraf_output"),
					testAccCheckTelegrafStatus("disabled"),
				),
			},
		},
	})
}

func TestAccTelegrafOutputResource_CreateBlocked(t *testing.T) {
	telegrafPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_telegraf_output" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
