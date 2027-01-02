package proxy_test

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
	"time"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func proxyPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-squid", "/api/proxy/settings/get")
}

// proxyAPI calls the OPNsense API directly, for checks the provider can't make.
func proxyAPI(method, path string, body any) (map[string]any, error) {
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

// testAccCheckSquid waits for the proxy service status and checks whether a
// socket listens on addr (e.g. "127.0.0.1:13128"), read from the netstat
// diagnostics endpoint.
func testAccCheckSquid(status, addr string, listening bool) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var got string
		var found bool
		for i := 0; i < 15; i++ {
			res, err := proxyAPI(http.MethodGet, "proxy/service/status", nil)
			if err != nil {
				return err
			}
			got, _ = res["status"].(string)
			stats, err := proxyAPI(http.MethodGet, "diagnostics/interface/get_socket_statistics", nil)
			if err != nil {
				return err
			}
			found = hasListener(stats, addr)
			if got == status && found == listening {
				return nil
			}
			time.Sleep(2 * time.Second)
		}
		return fmt.Errorf("proxy status %q, listener on %s %v; want %q, %v", got, addr, found, status, listening)
	}
}

func hasListener(stats map[string]any, addr string) bool {
	sections, _ := stats["statistics"].(map[string]any)
	for _, rows := range sections {
		rows, _ := rows.(map[string]any)
		for _, row := range rows {
			row, _ := row.(map[string]any)
			local, _ := row["local"].(map[string]any)
			remote, _ := row["remote"].(map[string]any)
			if local == nil || remote == nil {
				continue
			}
			if fmt.Sprintf("%v:%v", local["address"], local["port"]) == addr && remote["address"] == "*" {
				return true
			}
		}
	}
	return false
}

// testAccDisableSquid runs after destroy, which only drops the settings
// singleton from state: it switches the proxy off and back to its defaults
// listener, so a failed step never leaves Squid running on the shared VM.
func testAccDisableSquid(*terraform.State) error {
	res, err := proxyAPI(http.MethodPost, "proxy/settings/set", map[string]any{"proxy": map[string]any{
		"general": map[string]any{"enabled": "0"},
		"forward": map[string]any{"interfaces": "", "port": "3128"},
	}})
	if err != nil {
		return err
	}
	if res["result"] != "saved" {
		return fmt.Errorf("disable proxy: %v", res)
	}
	if res, err = proxyAPI(http.MethodPost, "proxy/service/reconfigure", map[string]any{}); err != nil {
		return err
	}
	if res["status"] != "ok" {
		return fmt.Errorf("reconfigure proxy: %v", res)
	}
	return nil
}

// dsPairs pairs every attribute in the data source's state (which covers set
// elements) with the resource, plus the listed attributes.
func dsPairs(typ string, attrs ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		d := "data." + typ + ".test"
		ds, ok := s.RootModule().Resources[d]
		if !ok {
			return fmt.Errorf("%s not found in state", d)
		}
		keys := append([]string{"id"}, attrs...)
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

// objectConfig renders one object resource plus its data source, after any
// extra HCL the object depends on.
func objectConfig(typ, body string, extra ...string) string {
	pre := ""
	for _, e := range extra {
		pre += e + "\n"
	}
	return pre + fmt.Sprintf(`
resource %[1]q "test" {
  %[2]s
}

data %[1]q "test" {
  id = %[1]s.test.id
}
`, typ, body)
}

var notFoundRegexp = regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`)

func notFoundStep(typ string) resource.TestStep {
	return resource.TestStep{
		Config:      fmt.Sprintf(`data %q "test" { id = "00000000-0000-0000-0000-000000000000" }`, typ),
		ExpectError: notFoundRegexp,
	}
}
