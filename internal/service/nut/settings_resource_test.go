package nut_test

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

func nutPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-nut", "/api/nut/settings/get")
}

func testAccCheckNutDisabled(*terraform.State) error {
	var res map[string]any
	err := acctest.API(http.MethodGet, "nut/service/status", nil, &res)
	if err != nil {
		return err
	}
	if res["status"] != "disabled" {
		return fmt.Errorf("nut status is %v, want disabled", res["status"])
	}
	return nil
}

// testAccDisableNut switches NUT off: destroying the singleton only drops it
// from state, and a running NUT shuts the box down on a low battery warning.
func testAccDisableNut(*terraform.State) error {
	body := map[string]any{"nut": map[string]any{"general": map[string]string{"enable": "0"}}}
	if err := acctest.API(http.MethodPost, "nut/settings/set", body, nil); err != nil {
		return err
	}
	err := acctest.API(http.MethodPost, "nut/service/reconfigure", map[string]any{}, nil)
	return err
}

// testAccNutSettingsDataSourcePair pairs every attribute in the data source's
// state (set elements and passwords included) with the resource.
func testAccNutSettingsDataSourcePair(s *terraform.State) error {
	ds, ok := s.RootModule().Resources["data.opnsense_nut_settings.test"]
	if !ok {
		return fmt.Errorf("data.opnsense_nut_settings.test not found in state")
	}
	var checks []resource.TestCheckFunc
	for k := range ds.Primary.Attributes {
		if k != "%" {
			checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_nut_settings.test", k, "opnsense_nut_settings.test", k))
		}
	}
	if len(checks) < 32 {
		return fmt.Errorf("data source state has only %d attributes", len(checks))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)(s)
}

func testAccNutSettingsConfig(body string) string {
	return `
resource "opnsense_nut_settings" "test" {
` + body + `
}

data "opnsense_nut_settings" "test" {
  depends_on = [opnsense_nut_settings.test]
}
`
}

// NUT stays disabled throughout: there is no UPS on the test VM, and a running
// NUT shuts the box down on a low battery warning. The test proves each
// section saves, that reconfigure accepts the rendered configuration with
// OPNsense still reporting the service disabled, and puts the VM's values back.
func TestAccNutSettingsResource(t *testing.T) {
	nutPreCheck(t)
	restore := acctest.SnapshotSettings(t, "nut/settings/get", "nut/settings/set", "nut/service/reconfigure")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeAggregateTestCheckFunc(restore, testAccDisableNut),
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_nut_settings" "test" {}`,
				ResourceName:       "opnsense_nut_settings.test",
				ImportState:        true,
				ImportStateId:      "nut_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccNutSettingsConfig(`
  enabled            = false
  mode               = "netclient"
  name               = "tfacc-ups"
  listen             = ["127.0.0.1"]
  admin_password     = "tfacc-admin"
  monitor_password   = "tfacc-mon"
  usbhid_enabled = false
  usbhid_args    = ["port=auto", "tfacc0=1"]
  apcsmart_enabled = false
  apcsmart_args    = ["port=auto", "tfacc1=1"]
  bcmxcpusb_enabled = false
  bcmxcpusb_args    = ["port=auto", "tfacc2=1"]
  blazerusb_enabled = false
  blazerusb_args    = ["port=auto", "tfacc3=1"]
  blazerser_enabled = false
  blazerser_args    = ["port=auto", "tfacc4=1"]
  qx_enabled = false
  qx_args    = ["port=auto", "tfacc5=1"]
  riello_enabled = false
  riello_args    = ["port=auto", "tfacc6=1"]
  snmp_enabled = false
  snmp_args    = ["port=auto", "tfacc7=1"]
  apcupsd_enabled    = false
  apcupsd_hostname   = "ups.example.com"
  apcupsd_port       = 3551
  netclient_enabled  = false
  netclient_address  = "192.0.2.30"
  netclient_port     = 3494
  netclient_user     = "tfacc"
  netclient_password = "tfacc-net"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "mode", "netclient"),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "name", "tfacc-ups"),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "listen.#", "1"),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "admin_password", "tfacc-admin"),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "monitor_password", "tfacc-mon"),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "snmp_args.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_nut_settings.test", "snmp_args.*", "tfacc7=1"),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "apcupsd_hostname", "ups.example.com"),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "apcupsd_port", "3551"),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "netclient_address", "192.0.2.30"),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "netclient_port", "3494"),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "netclient_password", "tfacc-net"),
					testAccNutSettingsDataSourcePair,
					testAccCheckNutDisabled,
				),
			},
			{
				// Unset attributes keep their values; empty values clear.
				Config: testAccNutSettingsConfig(`
  riello_args       = []
  apcupsd_port      = -1
  netclient_user    = ""
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "riello_args.#", "0"),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "apcupsd_port", "-1"),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "netclient_user", ""),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "name", "tfacc-ups"),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "usbhid_args.#", "2"),
					testAccNutSettingsDataSourcePair,
					testAccCheckNutDisabled,
				),
			},
			{
				Config: testAccNutSettingsConfig(`
  enabled            = false
  mode               = "standalone"
  name               = "UPSName"
  listen             = ["127.0.0.1", "::1"]
  admin_password     = "Password"
  monitor_password   = "Password"
  usbhid_enabled = false
  usbhid_args    = ["port=auto"]
  apcsmart_enabled = false
  apcsmart_args    = ["port=auto"]
  bcmxcpusb_enabled = false
  bcmxcpusb_args    = ["port=auto"]
  blazerusb_enabled = false
  blazerusb_args    = ["port=auto"]
  blazerser_enabled = false
  blazerser_args    = ["port=auto"]
  qx_enabled = false
  qx_args    = ["port=auto"]
  riello_enabled = false
  riello_args    = ["port=auto"]
  snmp_enabled = false
  snmp_args    = ["community=public"]
  apcupsd_enabled    = false
  apcupsd_hostname   = "localhost"
  apcupsd_port       = -1
  netclient_enabled  = false
  netclient_address  = ""
  netclient_port     = 3493
  netclient_user     = ""
  netclient_password = ""
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "listen.#", "2"),
					resource.TestCheckResourceAttr("opnsense_nut_settings.test", "netclient_password", ""),
					testAccNutSettingsDataSourcePair,
					testAccCheckNutDisabled,
				),
			},
		},
	})
}

func TestAccNutSettingsResource_CreateBlocked(t *testing.T) {
	nutPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_nut_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}
