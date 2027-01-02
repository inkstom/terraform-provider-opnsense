package zerotier_test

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

func zerotierPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-zerotier", "/api/zerotier/settings/get")
}

// zerotierAPI calls the OPNsense API directly, for checks the provider can't make.
func zerotierAPI(method, path string, body any) (map[string]any, error) {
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

// testAccCheckZerotierDisabled proves the set left ZeroTier off: the test never
// enables it, since a running ZeroTier contacts the ZeroTier root servers.
func testAccCheckZerotierDisabled(*terraform.State) error {
	res, err := zerotierAPI(http.MethodGet, "zerotier/settings/status", nil)
	if err != nil {
		return err
	}
	if res["result"] != "disabled" {
		return fmt.Errorf("zerotier status is %v, want disabled", res["result"])
	}
	return nil
}

// testAccDisableZerotier switches ZeroTier off in case a failed step left it
// on: destroying a singleton only drops it from state. The set also stops it.
func testAccDisableZerotier(*terraform.State) error {
	_, err := zerotierAPI(http.MethodPost, "zerotier/settings/set", map[string]any{"zerotier": map[string]string{"enabled": "0"}})
	return err
}

// The test VM has ZeroTier disabled with no token and an empty local.conf
// (read back as {}); the last step puts those back.
func TestAccZerotierSettingsResource(t *testing.T) {
	zerotierPreCheck(t)

	const r = "opnsense_zerotier_settings.test"
	config := func(body string) string {
		return `
resource "opnsense_zerotier_settings" "test" {
` + body + `
}

data "opnsense_zerotier_settings" "test" {
  depends_on = [opnsense_zerotier_settings.test]
}
`
	}
	pairs := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttrPair("data.opnsense_zerotier_settings.test", "id", r, "id"),
		resource.TestCheckResourceAttrPair("data.opnsense_zerotier_settings.test", "enabled", r, "enabled"),
		resource.TestCheckResourceAttrPair("data.opnsense_zerotier_settings.test", "api_access_token", r, "api_access_token"),
		resource.TestCheckResourceAttrPair("data.opnsense_zerotier_settings.test", "local_conf", r, "local_conf"),
	)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccDisableZerotier,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_zerotier_settings" "test" {}`,
				ResourceName:       r,
				ImportState:        true,
				ImportStateId:      "zerotier_settings",
				ImportStatePersist: true,
			},
			{
				Config: config(`
  enabled          = false
  api_access_token = "tfacc-fake-token"
  local_conf       = jsonencode({ settings = { primaryPort = 19993 } })
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "enabled", "false"),
					resource.TestCheckResourceAttr(r, "api_access_token", "tfacc-fake-token"),
					resource.TestCheckResourceAttr(r, "local_conf", `{"settings":{"primaryPort":19993}}`),
					pairs,
					testAccCheckZerotierDisabled,
				),
			},
			{
				Config: config(`
  api_access_token = ""
  local_conf       = "{}"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "enabled", "false"),
					resource.TestCheckResourceAttr(r, "api_access_token", ""),
					resource.TestCheckResourceAttr(r, "local_conf", "{}"),
					pairs,
					testAccCheckZerotierDisabled,
				),
			},
			{
				ResourceName:      r,
				ImportState:       true,
				ImportStateId:     "zerotier_settings",
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccZerotierSettingsResource_CreateBlocked(t *testing.T) {
	zerotierPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      `resource "opnsense_zerotier_settings" "test" {}`,
			ExpectError: regexp.MustCompile("Import Required"),
		}},
	})
}
