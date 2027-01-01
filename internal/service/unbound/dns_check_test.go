package unbound_test

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccCheckDNSAnswer asks the firewall's own Unbound (Diagnostics: DNS Lookup)
// for name and checks whether an answer of type qtype contains want. An IP
// address as name is a PTR lookup.
func testAccCheckDNSAnswer(name, qtype, want string, present bool) resource.TestCheckFunc {
	return func(*terraform.State) error {
		body, _ := json.Marshal(map[string]any{"dns": map[string]any{"settings": map[string]string{"server": "127.0.0.1", "hostname": name}}})
		req, err := http.NewRequest(http.MethodPost, os.Getenv("OPNSENSE_URI")+"/api/diagnostics/dns_diagnostics/set", bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.SetBasicAuth(os.Getenv("OPNSENSE_API_KEY"), os.Getenv("OPNSENSE_API_SECRET"))
		client := &http.Client{Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true"},
		}}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		var out struct {
			Response map[string]json.RawMessage `json:"response"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			return err
		}
		var answers struct {
			Answers []string `json:"answers"`
		}
		if raw, ok := out.Response[qtype]; ok {
			if err := json.Unmarshal(raw, &answers); err != nil {
				return err
			}
		}
		found := false
		for _, a := range answers.Answers {
			found = found || strings.Contains(a, want)
		}
		if found != present {
			return fmt.Errorf("%s %s answers %q: containing %q = %v, want %v", name, qtype, answers.Answers, want, found, present)
		}
		return nil
	}
}
