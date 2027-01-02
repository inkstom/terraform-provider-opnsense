package telegraf_test

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func telegrafPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-telegraf", "/api/telegraf/general/get")
}

func testAccCheckTelegrafStatus(want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var res map[string]any
		err := acctest.API(http.MethodGet, "telegraf/service/status", nil, &res)
		if err != nil {
			return err
		}
		if res["status"] != want {
			return fmt.Errorf("telegraf status is %v, want %s", res["status"], want)
		}
		return nil
	}
}

// testAccDisableTelegraf switches telegraf off: destroying the singleton only drops
// it from state, so a failed step would otherwise leave telegraf running.
func testAccDisableTelegraf(*terraform.State) error {
	body := map[string]any{"general": map[string]string{"enabled": "0"}}
	if err := acctest.API(http.MethodPost, "telegraf/general/set", body, nil); err != nil {
		return err
	}
	err := acctest.API(http.MethodPost, "telegraf/service/reconfigure", map[string]any{}, nil)
	return err
}
