package dnscryptproxy_test

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func dnscryptPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-dnscrypt-proxy", "/api/dnscryptproxy/general/get")
}

func testAccCheckDnscryptStatus(want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var res map[string]any
		err := acctest.API(http.MethodGet, "dnscryptproxy/service/status", nil, &res)
		if err != nil {
			return err
		}
		if res["status"] != want {
			return fmt.Errorf("dnscrypt-proxy status is %v, want %s", res["status"], want)
		}
		return nil
	}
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
