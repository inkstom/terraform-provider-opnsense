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
