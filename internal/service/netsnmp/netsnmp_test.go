package netsnmp_test

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func snmpPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-net-snmp", "/api/netsnmp/general/get")
}

func testAccCheckSnmpStatus(want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var res map[string]any
		err := acctest.API(http.MethodGet, "netsnmp/service/status", nil, &res)
		if err != nil {
			return err
		}
		if res["status"] != want {
			return fmt.Errorf("snmpd status is %v, want %s", res["status"], want)
		}
		return nil
	}
}

// testAccDisableSnmp switches snmpd off: destroying the singleton only drops
// it from state, so a failed step would otherwise leave snmpd running.
func testAccDisableSnmp(*terraform.State) error {
	body := map[string]any{"general": map[string]string{"enabled": "0"}}
	if err := acctest.API(http.MethodPost, "netsnmp/general/set", body, nil); err != nil {
		return err
	}
	err := acctest.API(http.MethodPost, "netsnmp/service/reconfigure", map[string]any{}, nil)
	return err
}
