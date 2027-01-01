package haproxy_test

import (
	"archive/zip"
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// haproxyRawCall calls the OPNsense API and decodes the JSON reply into out.
func haproxyRawCall(method, path string, body, out any) error {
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

// testAccCheckHAProxyRendered renders the HAProxy configuration through the
// plugin's configtest (template reload, export of Lua scripts, error files
// and map files to /tmp/haproxy, then haproxy -c), fails on an HAProxy alert,
// and hands check the rendered haproxy.conf.staging and the exported files
// (keyed by path, e.g. tmp/haproxy/mapfiles/<id>.txt). This works while the
// HAProxy service is disabled. The export archive is updated in place, so it
// can still hold files of deleted objects: match on content unique to the run.
func testAccCheckHAProxyRendered(check func(conf string, files map[string]string) error) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var test struct {
			Result string `json:"result"`
		}
		if err := haproxyRawCall(http.MethodGet, "haproxy/service/configtest", nil, &test); err != nil {
			return err
		}
		if strings.Contains(test.Result, "[ALERT]") {
			return fmt.Errorf("haproxy configtest failed:\n%s", test.Result)
		}

		var export struct {
			Content string `json:"content"`
		}
		if err := haproxyRawCall(http.MethodGet, "haproxy/export/download/all", nil, &export); err != nil {
			return err
		}
		raw, err := base64.StdEncoding.DecodeString(export.Content)
		if err != nil {
			return err
		}
		z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
		if err != nil {
			return err
		}
		files := map[string]string{}
		for _, f := range z.File {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			b, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return err
			}
			files[f.Name] = string(b)
		}
		return check(files["usr/local/etc/haproxy.conf.staging"], files)
	}
}

// haproxyExported reports whether a file below dir (e.g. "errorfiles")
// holds exactly content.
func haproxyExported(files map[string]string, dir, content string) error {
	for name, c := range files {
		if strings.HasPrefix(name, "tmp/haproxy/"+dir+"/") && c == content {
			return nil
		}
	}
	return fmt.Errorf("no file in /tmp/haproxy/%s holds %q", dir, content)
}

// haproxyConfContains fails unless the rendered configuration holds every want.
func haproxyConfContains(conf string, want ...string) error {
	for _, w := range want {
		if !strings.Contains(conf, w) {
			return fmt.Errorf("rendered haproxy.conf does not contain %q:\n%s", w, conf)
		}
	}
	return nil
}

var spaces = regexp.MustCompile(`[ \t]+`)

// testAccCheckHAProxyConfig checks the rendered haproxy.conf for lines
// matching each pattern, or for none of them with absent set. Runs of blanks
// collapse to one space.
func testAccCheckHAProxyConfig(absent bool, patterns ...string) resource.TestCheckFunc {
	return testAccCheckHAProxyRendered(func(conf string, _ map[string]string) error {
		conf = spaces.ReplaceAllString(conf, " ")
		for _, p := range patterns {
			if found := regexp.MustCompile(`(?m)` + p).MatchString(conf); found == absent {
				return fmt.Errorf("haproxy.conf: pattern %q found=%v, want %v", p, found, !absent)
			}
		}
		return nil
	})
}
