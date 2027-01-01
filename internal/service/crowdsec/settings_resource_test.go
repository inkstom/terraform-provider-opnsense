package crowdsec_test

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func crowdsecPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-crowdsec", "/api/crowdsec/general/get")
}

// crowdsecAPI calls the OPNsense API directly, for checks the provider can't make.
func crowdsecAPI(method, path string, body any) (map[string]any, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, os.Getenv("OPNSENSE_URI")+"/api/"+path, r)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.SetBasicAuth(os.Getenv("OPNSENSE_API_KEY"), os.Getenv("OPNSENSE_API_SECRET"))
	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true"},
	}}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	out := map[string]any{}
	return out, json.NewDecoder(resp.Body).Decode(&out)
}

// testAccCheckCrowdsecDisabled checks that the service status reflects the
// settings: with the agent, LAPI and bouncer off, OPNsense reports "disabled".
func testAccCheckCrowdsecDisabled(*terraform.State) error {
	res, err := crowdsecAPI(http.MethodGet, "crowdsec/service/status", nil)
	if err != nil {
		return err
	}
	if res["status"] != "disabled" {
		return fmt.Errorf("crowdsec status is %v, want disabled", res["status"])
	}
	return nil
}

// testAccDisableCrowdsec switches every CrowdSec component off: destroying the
// singleton only drops it from state, and a failed step must not leave the
// agent or bouncer running.
func testAccDisableCrowdsec(*terraform.State) error {
	off := map[string]string{"agent_enabled": "0", "lapi_enabled": "0", "firewall_bouncer_enabled": "0", "rules_enabled": "0"}
	if _, err := crowdsecAPI(http.MethodPost, "crowdsec/general/set", map[string]any{"general": off}); err != nil {
		return err
	}
	_, err := crowdsecAPI(http.MethodPost, "crowdsec/service/reconfigure", map[string]any{})
	return err
}

// The test VM keeps every CrowdSec component off (enabling them talks to the
// CrowdSec central API and loads pf blocklists), so the test changes the
// other settings, proves reconfigure accepts them and OPNsense still reports
// the service disabled, then puts the VM's values back.
func TestAccCrowdsecSettingsResource(t *testing.T) {
	crowdsecPreCheck(t)

	config := func(body string) string {
		return `
resource "opnsense_crowdsec_settings" "test" {
` + body + `
}

data "opnsense_crowdsec_settings" "test" {
  depends_on = [opnsense_crowdsec_settings.test]
}
`
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccDisableCrowdsec,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_crowdsec_settings" "test" {}`,
				ResourceName:       "opnsense_crowdsec_settings.test",
				ImportState:        true,
				ImportStateId:      "crowdsec_settings",
				ImportStatePersist: true,
			},
			{
				Config: config(`
  agent_enabled             = false
  lapi_enabled              = false
  firewall_bouncer_enabled  = false
  enroll_key                = "tfacc0123456789"
  lapi_manual_configuration = true
  lapi_listen_address       = "192.0.2.10"
  lapi_listen_port          = 18080
  rules_enabled             = false
  rules_log                 = true
  rules_tag                 = "tfacc"
  firewall_bouncer_verbose  = true
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_crowdsec_settings.test", "enroll_key", "tfacc0123456789"),
					resource.TestCheckResourceAttr("opnsense_crowdsec_settings.test", "lapi_manual_configuration", "true"),
					resource.TestCheckResourceAttr("opnsense_crowdsec_settings.test", "lapi_listen_address", "192.0.2.10"),
					resource.TestCheckResourceAttr("opnsense_crowdsec_settings.test", "lapi_listen_port", "18080"),
					resource.TestCheckResourceAttr("opnsense_crowdsec_settings.test", "rules_log", "true"),
					resource.TestCheckResourceAttr("opnsense_crowdsec_settings.test", "rules_tag", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_crowdsec_settings.test", "firewall_bouncer_verbose", "true"),
					testAccCrowdsecSettingsDataSourcePair(),
					testAccCheckCrowdsecDisabled,
				),
			},
			{
				// Only lapi_listen_port changes; unset attributes keep their values.
				Config: config(`
  lapi_listen_port = 18081
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_crowdsec_settings.test", "lapi_listen_port", "18081"),
					resource.TestCheckResourceAttr("opnsense_crowdsec_settings.test", "rules_tag", "tfacc"),
					resource.TestCheckResourceAttr("opnsense_crowdsec_settings.test", "agent_enabled", "false"),
					testAccCrowdsecSettingsDataSourcePair(),
				),
			},
			{
				Config: config(`
  agent_enabled             = false
  lapi_enabled              = false
  firewall_bouncer_enabled  = false
  enroll_key                = ""
  lapi_manual_configuration = false
  lapi_listen_address       = "127.0.0.1"
  lapi_listen_port          = 8080
  rules_enabled             = false
  rules_log                 = false
  rules_tag                 = ""
  firewall_bouncer_verbose  = false
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_crowdsec_settings.test", "enroll_key", ""),
					resource.TestCheckResourceAttr("opnsense_crowdsec_settings.test", "rules_tag", ""),
					testAccCrowdsecSettingsDataSourcePair(),
					testAccCheckCrowdsecDisabled,
				),
			},
		},
	})
}

func TestAccCrowdsecSettingsResource_CreateBlocked(t *testing.T) {
	crowdsecPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_crowdsec_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

func testAccCrowdsecSettingsDataSourcePair() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range []string{"agent_enabled", "lapi_enabled", "firewall_bouncer_enabled", "enroll_key", "lapi_manual_configuration",
		"lapi_listen_address", "lapi_listen_port", "rules_enabled", "rules_log", "rules_tag", "firewall_bouncer_verbose", "id"} {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_crowdsec_settings.test", a, "opnsense_crowdsec_settings.test", a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}
