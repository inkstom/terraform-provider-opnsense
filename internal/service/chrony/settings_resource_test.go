package chrony_test

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func chronyPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-chrony", "/api/chrony/general/get")
}

// chronyAPI calls the OPNsense API directly, for checks the provider can't make.
func chronyAPI(method, path string, body any) (map[string]any, error) {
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

func testAccCheckChronyStatus(want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		res, err := chronyAPI(http.MethodGet, "chrony/service/status", nil)
		if err != nil {
			return err
		}
		if res["status"] != want {
			return fmt.Errorf("chrony status is %v, want %s", res["status"], want)
		}
		return nil
	}
}

// testAccCheckChronySource checks that the running chronyd uses peer, from
// chronyc sources as the API reports it.
func testAccCheckChronySource(peer string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		res, err := chronyAPI(http.MethodGet, "chrony/service/chronysources", nil)
		if err != nil {
			return err
		}
		if out, _ := res["response"].(string); !strings.Contains(out, peer) {
			return fmt.Errorf("chronyc sources does not list %s: %q", peer, out)
		}
		return nil
	}
}

// testAccDisableChrony switches Chrony off: destroying the singleton only
// drops it from state, so a failed step would otherwise leave chronyd running.
func testAccDisableChrony(*terraform.State) error {
	body := map[string]any{"general": map[string]string{"enabled": "0"}}
	if _, err := chronyAPI(http.MethodPost, "chrony/general/set", body); err != nil {
		return err
	}
	_, err := chronyAPI(http.MethodPost, "chrony/service/reconfigure", map[string]any{})
	return err
}

// The test VM has Chrony disabled with the plugin's defaults; the last step
// puts those back. The second step starts chronyd with documentation-range
// peers (nothing answers, so the clock is never stepped) and reads them back
// from chronyc sources.
func TestAccChronySettingsResource(t *testing.T) {
	chronyPreCheck(t)

	config := func(body string) string {
		return `
resource "opnsense_chrony_settings" "test" {
` + body + `
}

data "opnsense_chrony_settings" "test" {
  depends_on = [opnsense_chrony_settings.test]
}
`
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccDisableChrony,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_chrony_settings" "test" {}`,
				ResourceName:       "opnsense_chrony_settings.test",
				ImportState:        true,
				ImportStateId:      "chrony_settings",
				ImportStatePersist: true,
			},
			{
				Config: config(`
  enabled              = true
  port                 = 1323
  nts_client           = false
  nts_ignore_cert_time = false
  peers                = ["192.0.2.123", "198.51.100.123"]
  fallback_peer        = "192.0.2.124"
  allowed_networks     = ["192.0.2.0/24", "2001:db8::/32"]
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_chrony_settings.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_chrony_settings.test", "port", "1323"),
					resource.TestCheckResourceAttr("opnsense_chrony_settings.test", "peers.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_chrony_settings.test", "peers.*", "198.51.100.123"),
					resource.TestCheckResourceAttr("opnsense_chrony_settings.test", "fallback_peer", "192.0.2.124"),
					resource.TestCheckResourceAttr("opnsense_chrony_settings.test", "allowed_networks.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_chrony_settings.test", "allowed_networks.*", "2001:db8::/32"),
					testAccChronySettingsDataSourcePair(),
					testAccCheckChronyStatus("running"),
					testAccCheckChronySource("192.0.2.123"),
				),
			},
			{
				// Unset attributes keep their values.
				Config: config(`
  enabled              = false
  nts_client           = true
  nts_ignore_cert_time = true
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_chrony_settings.test", "nts_client", "true"),
					resource.TestCheckResourceAttr("opnsense_chrony_settings.test", "nts_ignore_cert_time", "true"),
					resource.TestCheckResourceAttr("opnsense_chrony_settings.test", "port", "1323"),
					resource.TestCheckResourceAttr("opnsense_chrony_settings.test", "peers.#", "2"),
					testAccChronySettingsDataSourcePair(),
					testAccCheckChronyStatus("disabled"),
				),
			},
			{
				Config: config(`
  enabled              = false
  port                 = 323
  nts_client           = false
  nts_ignore_cert_time = false
  peers                = ["0.opnsense.pool.ntp.org"]
  fallback_peer        = ""
  allowed_networks     = []
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_chrony_settings.test", "fallback_peer", ""),
					resource.TestCheckResourceAttr("opnsense_chrony_settings.test", "allowed_networks.#", "0"),
					testAccChronySettingsDataSourcePair(),
					testAccCheckChronyStatus("disabled"),
				),
			},
		},
	})
}

func TestAccChronySettingsResource_CreateBlocked(t *testing.T) {
	chronyPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_chrony_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

// testAccChronySettingsDataSourcePair pairs every attribute in the data
// source's state (set elements included) with the resource.
func testAccChronySettingsDataSourcePair() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		ds, ok := s.RootModule().Resources["data.opnsense_chrony_settings.test"]
		if !ok {
			return fmt.Errorf("data.opnsense_chrony_settings.test not found in state")
		}
		var checks []resource.TestCheckFunc
		for k := range ds.Primary.Attributes {
			if k != "%" {
				checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_chrony_settings.test", k, "opnsense_chrony_settings.test", k))
			}
		}
		if len(checks) < 8 {
			return fmt.Errorf("data source state has only %d attributes", len(checks))
		}
		return resource.ComposeAggregateTestCheckFunc(checks...)(s)
	}
}
