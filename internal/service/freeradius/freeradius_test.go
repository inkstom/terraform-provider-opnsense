package freeradius_test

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

func freeradiusPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-freeradius", "/api/freeradius/general/get")
}

// freeradiusAPI calls the OPNsense API directly, for checks the provider can't make.
func freeradiusAPI(method, path string, body any) (map[string]any, error) {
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

// newFieldsPreCheck skips unless the plugin has the os-freeradius 1.10.3
// fields (OPNsense 26.7).
func newFieldsPreCheck(t *testing.T) {
	t.Helper()
	freeradiusPreCheck(t)
	res, err := freeradiusAPI(http.MethodGet, "freeradius/eap/get", nil)
	if err != nil {
		t.Fatal(err)
	}
	if eap, _ := res["eap"].(map[string]any); eap["default_eap_ttls_type"] == nil {
		t.Skip("os-freeradius before 1.10.3 (OPNsense 26.7) has no default_eap_ttls_type or fallbackvlan_any_service")
	}
}

// testAccCheckRadiusdStatus asserts freeradius/service/status: "running" means
// radiusd accepted the rendered configuration.
func testAccCheckRadiusdStatus(want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		res, err := freeradiusAPI(http.MethodGet, "freeradius/service/status", nil)
		if err != nil {
			return err
		}
		if res["status"] != want {
			return fmt.Errorf("radiusd status is %v, want %s", res["status"], want)
		}
		return nil
	}
}

// testAccDisableFreeradius switches radiusd off: destroying the singleton only
// drops it from state, so a failed step would otherwise leave radiusd running.
func testAccDisableFreeradius(*terraform.State) error {
	body := map[string]any{"general": map[string]string{"enabled": "0"}}
	if _, err := freeradiusAPI(http.MethodPost, "freeradius/general/set", body); err != nil {
		return err
	}
	_, err := freeradiusAPI(http.MethodPost, "freeradius/service/reconfigure", map[string]any{})
	return err
}

// dsPairs pairs every attribute in the data source's state (which covers set
// elements) with the resource.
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

// withDataSource appends the data source that reads the resource back.
func withDataSource(typ, body string) string {
	return fmt.Sprintf("%s\n\ndata %q \"test\" {\n  id = %s.test.id\n}\n", body, typ, typ)
}

// testAccObject applies each body (the key "" in a step holds the resource body, the rest are expected attributes) as opnsense_freeradius_<typ>.test (extra is
// added to every config), checks attrs and pairs the data source with the
// resource, and verifies import after the first step. The last body should
// omit every optional attribute, to catch null-vs-default diffs.
func testAccObject(t *testing.T, typ, extra string, steps ...map[string]string) {
	t.Helper()
	full := "opnsense_freeradius_" + typ
	var ts []resource.TestStep
	for i, s := range steps {
		var checks []resource.TestCheckFunc
		for k, v := range s {
			if k != "" {
				checks = append(checks, resource.TestCheckResourceAttr(full+".test", k, v))
			}
		}
		checks = append(checks, dsPairs(full))
		ts = append(ts, resource.TestStep{
			Config: withDataSource(full, fmt.Sprintf("%s\nresource %q \"test\" {\n%s\n}", extra, full, s[""])),
			Check:  resource.ComposeAggregateTestCheckFunc(checks...),
		})
		if i == 0 {
			ts = append(ts, resource.TestStep{ResourceName: full + ".test", ImportState: true, ImportStateVerify: true})
		}
	}
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories, Steps: ts})
}

func TestAccFreeradiusDataSources_NotFound(t *testing.T) {
	freeradiusPreCheck(t)
	for _, typ := range []string{"client", "avpair", "user", "home_server", "home_server_pool", "realm", "dhcp_pool", "dhcp_lease", "ldap_group"} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      fmt.Sprintf(`data "opnsense_freeradius_%s" "test" { id = "00000000-0000-0000-0000-000000000000" }`, typ),
					ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
				}},
			})
		})
	}
}

func TestAccFreeradiusSingletons_CreateBlocked(t *testing.T) {
	freeradiusPreCheck(t)
	for _, typ := range []string{"settings", "eap", "ldap"} {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      fmt.Sprintf(`resource "opnsense_freeradius_%s" "test" {}`, typ),
					ExpectError: regexp.MustCompile("Import Required"),
				}},
			})
		})
	}
}
