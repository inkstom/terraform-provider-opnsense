package telegraf_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Telegraf stays disabled, so this proves read-back and a successful
// reconfigure; the last step puts the test VM's plugin defaults back.
func TestAccTelegrafInputResource(t *testing.T) {
	telegrafPreCheck(t)
	restore := acctest.SnapshotSettings(t, "telegraf/input/get", "telegraf/input/set", "telegraf/service/reconfigure")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableTelegraf),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_telegraf_input" "test" {}`,
				ResourceName:       "opnsense_telegraf_input.test",
				ImportState:        true,
				ImportStateId:      "telegraf_input",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "opnsense_telegraf_input" "test" {
  cpu                        = false
  cpu_per_cpu                = false
  cpu_total                  = false
  collect_cpu_time           = true
  disk                       = false
  disk_mount_points          = "/var"
  disk_ignore_fs             = ["devfs", "tmpfs"]
  disk_io                    = false
  internet_speed             = true
  internet_speed_saving      = true
  internet_speed_interval    = 720
  mem                        = false
  processes                  = false
  swap                       = true
  system                     = false
  network                    = true
  pf                         = true
  ping                       = true
  ping_count                 = 3
  ping_hosts                 = ["192.0.2.1", "198.51.100.1"]
  ping6                      = true
  ping6_count                = 2
  ping6_hosts                = ["2001:db8::1"]
  haproxy                    = true
  zfs                        = true
  ntpq                       = true
  ntpq_dns_lookup            = true
  intrusion_detection_alerts = true
  unbound                    = true
  apcupsd                    = true
  apcupsd_server             = "192.0.2.5"
}

data "opnsense_telegraf_input" "test" {
  depends_on = [opnsense_telegraf_input.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "cpu", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "cpu_per_cpu", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "cpu_total", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "collect_cpu_time", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "disk", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "disk_mount_points", "/var"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "disk_ignore_fs.#", "2"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "disk_io", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "internet_speed", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "internet_speed_saving", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "internet_speed_interval", "720"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "mem", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "processes", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "swap", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "system", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "network", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "pf", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ping", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ping_count", "3"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ping_hosts.#", "2"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ping6", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ping6_count", "2"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ping6_hosts.#", "1"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "haproxy", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "zfs", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ntpq", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ntpq_dns_lookup", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "intrusion_detection_alerts", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "unbound", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "apcupsd", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "apcupsd_server", "192.0.2.5"),
					acctest.DataSourcePairs("opnsense_telegraf_input"),
					testAccCheckTelegrafStatus("disabled"),
				),
			},
			{
				Config: `
resource "opnsense_telegraf_input" "test" {
  cpu                        = true
  cpu_per_cpu                = true
  cpu_total                  = true
  collect_cpu_time           = false
  disk                       = true
  disk_mount_points          = ""
  disk_ignore_fs             = []
  disk_io                    = true
  internet_speed             = false
  internet_speed_saving      = false
  internet_speed_interval    = 360
  mem                        = true
  processes                  = true
  swap                       = false
  system                     = true
  network                    = false
  pf                         = false
  ping                       = false
  ping_count                 = -1
  ping_hosts                 = []
  ping6                      = false
  ping6_count                = -1
  ping6_hosts                = []
  haproxy                    = false
  zfs                        = false
  ntpq                       = false
  ntpq_dns_lookup            = false
  intrusion_detection_alerts = false
  unbound                    = false
  apcupsd                    = false
  apcupsd_server             = ""
}

data "opnsense_telegraf_input" "test" {
  depends_on = [opnsense_telegraf_input.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "cpu", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "cpu_per_cpu", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "cpu_total", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "collect_cpu_time", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "disk", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "disk_mount_points", ""),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "disk_ignore_fs.#", "0"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "disk_io", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "internet_speed", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "internet_speed_saving", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "internet_speed_interval", "360"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "mem", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "processes", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "swap", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "system", "true"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "network", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "pf", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ping", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ping_count", "-1"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ping_hosts.#", "0"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ping6", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ping6_count", "-1"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ping6_hosts.#", "0"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "haproxy", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "zfs", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ntpq", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "ntpq_dns_lookup", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "intrusion_detection_alerts", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "unbound", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "apcupsd", "false"),
					resource.TestCheckResourceAttr("opnsense_telegraf_input.test", "apcupsd_server", ""),
					acctest.DataSourcePairs("opnsense_telegraf_input"),
				),
			},
		},
	})
}

func TestAccTelegrafInputResource_CreateBlocked(t *testing.T) {
	telegrafPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_telegraf_input" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
