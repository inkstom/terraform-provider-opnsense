package lldpd_test

import (
	"fmt"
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

func testAccCheckLldpdStatus(want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var res map[string]any
		err := acctest.API(http.MethodGet, "lldpd/service/status", nil, &res)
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
	var res map[string]any
	err := acctest.API(http.MethodGet, "lldpd/service/neighbor", nil, &res)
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
	if err := acctest.API(http.MethodPost, "lldpd/general/set", body, nil); err != nil {
		return err
	}
	err := acctest.API(http.MethodPost, "lldpd/service/reconfigure", map[string]any{}, nil)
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
