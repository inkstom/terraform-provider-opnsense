package nginx_test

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

// nginxPreCheck skips without TF_ACC and without the os-nginx plugin.
func nginxPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-nginx", "/api/nginx/settings/get")
}

func nginxAPI(method, path string, body, out any) error {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, os.Getenv("OPNSENSE_URI")+"/api/"+path, r)
	if err != nil {
		return err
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
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s %s: HTTP %d", method, path, resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// testAccCheckNginxConfig checks the configuration OPNsense rendered for
// nginx (`nginx -T` through settings/showconfig), with runs of blanks
// collapsed, and that nginx accepts it (settings/testconfig).
func testAccCheckNginxConfig(want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var show struct {
			Config []string `json:"config"`
		}
		if err := nginxAPI(http.MethodGet, "nginx/settings/showconfig", nil, &show); err != nil {
			return err
		}
		conf := regexp.MustCompile(`[ \t]+`).ReplaceAllString(strings.Join(show.Config, "\n"), " ")
		for _, w := range want {
			if !strings.Contains(conf, w) {
				return fmt.Errorf("rendered nginx config does not contain %q:\n%s", w, conf)
			}
		}
		var test struct {
			Response string `json:"response"`
		}
		if err := nginxAPI(http.MethodGet, "nginx/settings/testconfig", nil, &test); err != nil {
			return err
		}
		if !strings.Contains(test.Response, "config is ok") {
			return fmt.Errorf("nginx rejects the rendered config: %s", test.Response)
		}
		return nil
	}
}

// testAccCheckNginxStatus checks the service status: "running" or "stopped".
func testAccCheckNginxStatus(want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var out struct {
			Status string `json:"status"`
		}
		if err := nginxAPI(http.MethodGet, "nginx/service/status", nil, &out); err != nil {
			return err
		}
		if out.Status != want {
			return fmt.Errorf("nginx status is %q, want %q", out.Status, want)
		}
		return nil
	}
}

// testAccDisableNginx runs after destroy, which leaves the settings singleton
// in place: a failed step would otherwise leave nginx running for later tests.
func testAccDisableNginx(s *terraform.State) error {
	if err := nginxAPI(http.MethodPost, "nginx/settings/set",
		map[string]any{"nginx": map[string]any{"general": map[string]string{"enabled": "0"}}}, nil); err != nil {
		return err
	}
	if err := nginxAPI(http.MethodPost, "nginx/service/reconfigure", map[string]any{}, nil); err != nil {
		return err
	}
	return testAccCheckNginxStatus("stopped")(s)
}

// dsCovPairs pairs id and every attribute in the data source's state (which
// covers set elements) with the resource.
func dsCovPairs(typ string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		d := "data." + typ + ".test"
		ds, ok := s.RootModule().Resources[d]
		if !ok {
			return fmt.Errorf("%s not found in state", d)
		}
		checks := []resource.TestCheckFunc{resource.TestCheckResourceAttrPair(d, "id", typ+".test", "id")}
		for k := range ds.Primary.Attributes {
			if k != "%" {
				checks = append(checks, resource.TestCheckResourceAttrPair(d, k, typ+".test", k))
			}
		}
		return resource.ComposeAggregateTestCheckFunc(checks...)(s)
	}
}

func dataSources(types ...string) string {
	var b strings.Builder
	for _, t := range types {
		fmt.Fprintf(&b, "\ndata %q \"test\" {\n  id = %s.test.id\n}\n", t, t)
	}
	return b.String()
}

// testAccNotFound reads each data source type with a UUID that doesn't exist.
func testAccNotFound(t *testing.T, types []string) {
	for _, typ := range types {
		t.Run(typ, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config:      `data "` + typ + `" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
						ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
					},
				},
			})
		})
	}
}
