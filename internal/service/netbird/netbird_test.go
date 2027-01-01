package netbird_test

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

func netbirdPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-netbird", "/api/netbird/settings/get")
}

// netbirdAPI calls the OPNsense API directly, for checks the provider can't make.
func netbirdAPI(method, path string, body any) (map[string]any, error) {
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

// testAccCheckNetbirdDisabled proves the reconfigure left NetBird off: the
// tests never enable it, so it never contacts a management service.
func testAccCheckNetbirdDisabled(*terraform.State) error {
	res, err := netbirdAPI(http.MethodGet, "netbird/service/status", nil)
	if err != nil {
		return err
	}
	if res["status"] != "disabled" {
		return fmt.Errorf("netbird status is %v, want disabled", res["status"])
	}
	return nil
}

// testAccDisableNetbird switches NetBird off in case a failed step left it on:
// destroying a singleton only drops it from state.
func testAccDisableNetbird(*terraform.State) error {
	body := map[string]any{"settings": map[string]any{"general": map[string]string{"enable": "0"}}}
	if _, err := netbirdAPI(http.MethodPost, "netbird/settings/set", body); err != nil {
		return err
	}
	_, err := netbirdAPI(http.MethodPost, "netbird/service/reconfigure", map[string]any{})
	return err
}

// dsPairs pairs id and every attribute in the data source's state with the resource.
func dsPairs(typ string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		d := "data." + typ + ".test"
		ds, ok := s.RootModule().Resources[d]
		if !ok {
			return fmt.Errorf("%s not found in state", d)
		}
		keys := []string{"id"}
		for k := range ds.Primary.Attributes {
			if k != "%" {
				keys = append(keys, k)
			}
		}
		var checks []resource.TestCheckFunc
		for _, k := range keys {
			checks = append(checks, resource.TestCheckResourceAttrPair(d, k, typ+".test", k))
		}
		return resource.ComposeAggregateTestCheckFunc(checks...)(s)
	}
}

func TestAccNetbirdSingletons_CreateBlocked(t *testing.T) {
	netbirdPreCheck(t)

	for _, typ := range []string{"opnsense_netbird_settings", "opnsense_netbird_authentication"} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      `resource "` + typ + `" "test" {}`,
					ExpectError: regexp.MustCompile("Import Required"),
				}},
			})
		})
	}
}
