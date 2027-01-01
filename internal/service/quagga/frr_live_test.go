package quagga_test

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// frrAPI calls the OPNsense API directly and decodes the JSON reply into out.
func frrAPI(method, path string, body, out any) error {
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
	return json.NewDecoder(resp.Body).Decode(out)
}

func frrStatus() (string, error) {
	var out struct {
		Status string `json:"status"`
	}
	err := frrAPI(http.MethodGet, "quagga/service/status", nil, &out)
	return out.Status, err
}

// testAccCheckFRRRunningConfig checks that FRR runs and that its running
// configuration (vtysh "show running-config") contains every want string.
// FRR needs a moment after reconfigure, so it retries for a few seconds.
func testAccCheckFRRRunningConfig(want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var lastErr error
		for i := 0; i < 10; i++ {
			if i > 0 {
				time.Sleep(time.Second)
			}
			status, err := frrStatus()
			if err != nil {
				return err
			}
			if status != "running" {
				lastErr = fmt.Errorf("FRR service status is %q, want running", status)
				continue
			}
			var out struct {
				Response string `json:"response"`
			}
			if err := frrAPI(http.MethodGet, "quagga/diagnostics/generalrunningconfig", nil, &out); err != nil {
				return err
			}
			lastErr = nil
			for _, w := range want {
				if !strings.Contains(out.Response, w) {
					lastErr = fmt.Errorf("FRR running config does not contain %q:\n%s", w, out.Response)
					break
				}
			}
			if lastErr == nil {
				return nil
			}
		}
		return lastErr
	}
}

// frrSections maps each settings section to its API body key.
var frrSections = map[string]string{"general": "general", "bfd": "bfd", "bgp": "bgp", "rip": "rip", "static": "staticd"}

// testAccDisableFRR switches off the general settings and the given daemon
// sections after destroy, which only drops settings singletons from state:
// a failed step would otherwise leave FRR running for later tests.
func testAccDisableFRR(sections ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		for _, s := range append(sections, "general") {
			var res map[string]any
			body := map[string]any{frrSections[s]: map[string]string{"enabled": "0"}}
			if err := frrAPI(http.MethodPost, "quagga/"+s+"/set", body, &res); err != nil {
				return err
			}
		}
		var res map[string]any
		if err := frrAPI(http.MethodPost, "quagga/service/reconfigure", map[string]any{}, &res); err != nil {
			return err
		}
		if status, err := frrStatus(); err != nil || status != "disabled" {
			return fmt.Errorf("FRR service status after disabling: %q (%v)", status, err)
		}
		return nil
	}
}
