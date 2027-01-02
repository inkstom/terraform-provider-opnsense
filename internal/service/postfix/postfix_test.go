package postfix_test

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func postfixPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-postfix", "/api/postfix/general/get")
}

// postfixAPI calls the OPNsense API directly, for checks the provider can't make.
func postfixAPI(method, path string, body any) (map[string]any, error) {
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

func testAccCheckPostfixStatus(want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		res, err := postfixAPI(http.MethodGet, "postfix/service/status", nil)
		if err != nil {
			return err
		}
		if res["status"] != want {
			return fmt.Errorf("postfix status is %v, want %s", res["status"], want)
		}
		return nil
	}
}

// snapshotSettings saves a settings section (e.g. "general") before the test
// and returns a CheckDestroy that posts it back, reconfigures and checks that
// postfix is switched off again. Destroying a singleton only drops it from
// state, so this is what puts the shared VM back.
func snapshotSettings(t *testing.T, section string) resource.TestCheckFunc {
	t.Helper()
	res, err := postfixAPI(http.MethodGet, "postfix/"+section+"/get", nil)
	if err != nil {
		t.Fatalf("snapshot %s: %v", section, err)
	}
	orig, ok := res[section].(map[string]any)
	if !ok {
		t.Fatalf("snapshot %s: unexpected reply %v", section, res)
	}
	flat := map[string]string{}
	for k, v := range orig {
		flat[k] = flatten(v)
	}
	return func(*terraform.State) error {
		res, err := postfixAPI(http.MethodPost, "postfix/"+section+"/set", map[string]any{section: flat})
		if err != nil {
			return err
		}
		if res["result"] != "saved" {
			return fmt.Errorf("restore %s: %v", section, res)
		}
		if _, err := postfixAPI(http.MethodPost, "postfix/service/reconfigure", map[string]any{}); err != nil {
			return err
		}
		return testAccCheckPostfixStatus("disabled")(nil)
	}
}

// flatten turns an option map back into the comma list of its selected keys.
func flatten(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return fmt.Sprint(v)
	}
	var keys []string
	for k, o := range m {
		if opt, ok := o.(map[string]any); ok && fmt.Sprint(opt["selected"]) == "1" && k != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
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

// objectConfig renders one object resource plus its data source.
func objectConfig(typ, body string) string {
	return fmt.Sprintf(`
resource %[1]q "test" {
  %[2]s
}

data %[1]q "test" {
  id = %[1]s.test.id
}
`, typ, body)
}

// objectStep is one apply of an object test: the resource body and the
// attribute values to expect.
type objectStep struct {
	body  string
	attrs map[string]string
}

func (o objectStep) check(typ string) resource.TestCheckFunc {
	checks := []resource.TestCheckFunc{dsPairs(typ)}
	for k, v := range o.attrs {
		checks = append(checks, resource.TestCheckResourceAttr(typ+".test", k, v))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

// testObject applies the first step, imports it, then applies the rest.
// Postfix stays disabled, so the proof is the read-back plus a successful
// reconfigure: the plugin has no API view of its rendered map files.
func testObject(t *testing.T, typ string, first objectStep, rest ...objectStep) {
	postfixPreCheck(t)
	steps := []resource.TestStep{
		{Config: objectConfig(typ, first.body), Check: first.check(typ)},
		{ResourceName: typ + ".test", ImportState: true, ImportStateVerify: true},
	}
	for _, o := range rest {
		steps = append(steps, resource.TestStep{Config: objectConfig(typ, o.body), Check: o.check(typ)})
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

func testObjectNotFound(t *testing.T, typ string) {
	postfixPreCheck(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      fmt.Sprintf(`data %q "test" { id = "00000000-0000-0000-0000-000000000000" }`, typ),
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}
