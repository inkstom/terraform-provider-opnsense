package haproxy_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	sdkacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccHAProxyLuaScript(t *testing.T) {
	haproxyPreCheck(t)

	// Unique per run: the export archive can still hold older runs' files.
	// haproxy -c runs preloaded scripts, so the content must be valid Lua.
	marker := sdkacctest.RandString(10)
	content := func(n int) string {
		return fmt.Sprintf("core.register_service(\"tfacc_%s_%d\", \"http\", function(applet)\n  applet:set_status(200)\n  applet:start_response()\nend)\n", marker, n)
	}
	config := func(body string) string {
		return fmt.Sprintf(`
resource "opnsense_haproxy_lua_script" "test" {
%s
}

data "opnsense_haproxy_lua_script" "test" {
  id = opnsense_haproxy_lua_script.test.id
}
`, body)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(fmt.Sprintf(`
  name    = "tfacc-lua"
  content = %q
`, content(1))),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_haproxy_lua_script.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_haproxy_lua_script.test", "preload", "true"),
					resource.TestCheckResourceAttr("opnsense_haproxy_lua_script.test", "filename_scheme", "id"),
					resource.TestCheckResourceAttr("opnsense_haproxy_lua_script.test", "description", ""),
					testAccCheckHAProxyDataSource("opnsense_haproxy_lua_script.test"),
					testAccCheckHAProxyRendered(func(conf string, files map[string]string) error {
						if err := haproxyConfContains(conf, "# lua script: tfacc-lua\n"); err != nil {
							return err
						}
						return haproxyExported(files, "lua", content(1))
					}),
				),
			},
			{ResourceName: "opnsense_haproxy_lua_script.test", ImportState: true, ImportStateVerify: true},
			{
				Config: config(fmt.Sprintf(`
  name            = "tfacc-lua2"
  description     = "updated"
  filename_scheme = "name"
  content         = %q
`, content(2))),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_haproxy_lua_script.test", "filename_scheme", "name"),
					testAccCheckHAProxyDataSource("opnsense_haproxy_lua_script.test"),
					testAccCheckHAProxyRendered(func(conf string, files map[string]string) error {
						if err := haproxyConfContains(conf, "/tmp/haproxy/lua/tfacclua2.lua"); err != nil {
							return err
						}
						if files["tmp/haproxy/lua/tfacclua2.lua"] != content(2) {
							return fmt.Errorf("tfacclua2.lua holds %q", files["tmp/haproxy/lua/tfacclua2.lua"])
						}
						return nil
					}),
				),
			},
			{
				// A disabled script is not loaded.
				Config: config(fmt.Sprintf(`
  enabled         = false
  name            = "tfacc-lua2"
  filename_scheme = "name"
  content         = %q
`, content(2))),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_haproxy_lua_script.test", "enabled", "false"),
					testAccCheckHAProxyRendered(func(conf string, _ map[string]string) error {
						if haproxyConfContains(conf, "/tmp/haproxy/lua/tfacclua2.lua") == nil {
							return fmt.Errorf("disabled Lua script is still loaded")
						}
						return nil
					}),
				),
			},
		},
	})
}
