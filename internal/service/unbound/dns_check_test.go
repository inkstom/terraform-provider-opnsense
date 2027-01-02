package unbound_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccCheckDNSAnswer asks the firewall's own Unbound (Diagnostics: DNS Lookup)
// for name and checks whether an answer of type qtype contains want. An IP
// address as name is a PTR lookup.
func testAccCheckDNSAnswer(name, qtype, want string, present bool) resource.TestCheckFunc {
	return func(*terraform.State) error {
		body := map[string]any{"dns": map[string]any{"settings": map[string]string{"server": "127.0.0.1", "hostname": name}}}
		var out struct {
			Response map[string]json.RawMessage `json:"response"`
		}
		if err := acctest.API(http.MethodPost, "diagnostics/dns_diagnostics/set", body, &out); err != nil {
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
