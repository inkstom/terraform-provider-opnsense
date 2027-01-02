package acctest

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

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// API calls the OPNsense API directly, for checks the provider can't make.
// path is the part after /api/. A reply other than HTTP 200 is an error; the
// JSON reply is decoded into out unless out is nil.
func API(method, path string, body, out any) error {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, strings.TrimRight(os.Getenv("OPNSENSE_URI"), "/")+"/api/"+path, r)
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

// DataSourcePairs pairs id, attrs and every attribute in the state of
// data.<typ>.test (which covers set elements) with <typ>.test.
func DataSourcePairs(typ string, attrs ...string) resource.TestCheckFunc {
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

// SnapshotSettings saves a settings singleton (GET <get>) before the test and
// returns a CheckDestroy func that posts it back to <set> and calls
// <reconfigure> (skipped when empty). Destroying a singleton only drops it
// from state, and a failed step skips the steps that would put the values
// back, so this is what restores the shared VM. Option maps are saved as the
// comma list of their selected keys; object lists are left out, so the
// restore never touches them.
func SnapshotSettings(t *testing.T, get, set, reconfigure string) resource.TestCheckFunc {
	t.Helper()
	var res map[string]any
	if err := API(http.MethodGet, get, nil, &res); err != nil {
		t.Fatalf("snapshot %s: %s", get, err)
	}
	body := settingsBody(res)
	return func(*terraform.State) error {
		var out map[string]any
		if err := API(http.MethodPost, set, body, &out); err != nil {
			return fmt.Errorf("restore %s: %w", set, err)
		}
		// Plugins answer "saved" or "OK".
		if r, _ := out["result"].(string); !strings.EqualFold(r, "saved") && !strings.EqualFold(r, "ok") {
			return fmt.Errorf("restore %s: %v", set, out)
		}
		if reconfigure == "" {
			return nil
		}
		return API(http.MethodPost, reconfigure, map[string]any{}, nil)
	}
}

var uuidKey = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// settingsBody turns a settings get reply into a set body: option maps become
// the comma list of their selected keys; object lists (UUID-keyed maps or [])
// and maps left empty are dropped.
func settingsBody(m map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		switch v := v.(type) {
		case map[string]any:
			if sel, ok := selectedKeys(v); ok {
				out[k] = sel
			} else if sub := settingsBody(v); len(sub) > 0 && !uuidKeyed(v) {
				out[k] = sub
			}
		case []any:
			// An empty object list or relation field: posting "" to an
			// object list is an error, so leave it alone.
		default:
			out[k] = v
		}
	}
	return out
}

// selectedKeys reports whether m is an option map ({key: {value, selected}})
// and returns its selected keys, sorted, without the blank placeholder.
func selectedKeys(m map[string]any) (string, bool) {
	if len(m) == 0 {
		return "", false
	}
	var keys []string
	for k, o := range m {
		om, ok := o.(map[string]any)
		if !ok {
			return "", false
		}
		sel, ok := om["selected"]
		if !ok {
			return "", false
		}
		if s := fmt.Sprint(sel); (s == "1" || s == "true") && k != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return strings.Join(keys, ","), true
}

func uuidKeyed(m map[string]any) bool {
	for k := range m {
		if !uuidKey.MatchString(k) {
			return false
		}
	}
	return true
}
