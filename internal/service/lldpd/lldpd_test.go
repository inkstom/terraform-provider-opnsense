package lldpd_test

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func lldpdPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-lldpd", "/api/lldpd/general/get")
}

// lldpdAPI calls the OPNsense API directly, for checks the provider can't make.
func lldpdAPI(method, path string, body any) (map[string]any, error) {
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

func testAccCheckLldpdStatus(want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		res, err := lldpdAPI(http.MethodGet, "lldpd/service/status", nil)
		if err != nil {
			return err
		}
		if res["status"] != want {
			return fmt.Errorf("lldpd status is %v, want %s", res["status"], want)
		}
		return nil
	}
}

// testAccCheckLldpdNeighbors asks the running lldpd for its neighbor table
// through lldpcli; the reply is empty or an error while lldpd is down.
func testAccCheckLldpdNeighbors(*terraform.State) error {
	res, err := lldpdAPI(http.MethodGet, "lldpd/service/neighbor", nil)
	if err != nil {
		return err
	}
	if r, _ := res["response"].(string); !strings.Contains(r, "LLDP neighbors") {
		return fmt.Errorf("lldpcli did not answer: %v", res)
	}
	return nil
}

// testAccDisableLldpd switches lldpd off: destroying the singleton only drops
// it from state, so a failed step would otherwise leave lldpd running.
func testAccDisableLldpd(*terraform.State) error {
	body := map[string]any{"general": map[string]string{"enabled": "0"}}
	if _, err := lldpdAPI(http.MethodPost, "lldpd/general/set", body); err != nil {
		return err
	}
	_, err := lldpdAPI(http.MethodPost, "lldpd/service/reconfigure", map[string]any{})
	return err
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
