package haproxy_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	sdkacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccHAProxyMapFile(t *testing.T) {
	haproxyPreCheck(t)

	// Unique per run: the export archive can still hold older runs' files.
	marker := sdkacctest.RandString(10)
	config := func(body string) string {
		return fmt.Sprintf(`
resource "opnsense_haproxy_map_file" "test" {
%s
}

data "opnsense_haproxy_map_file" "test" {
  id = opnsense_haproxy_map_file.test.id
}
`, body)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(`  name = "tfacc-mapfile"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_haproxy_map_file.test", "type", "dom"),
					resource.TestCheckResourceAttr("opnsense_haproxy_map_file.test", "description", ""),
					resource.TestCheckResourceAttr("opnsense_haproxy_map_file.test", "content", ""),
					resource.TestCheckResourceAttr("opnsense_haproxy_map_file.test", "url", ""),
					testAccCheckHAProxyDataSource("opnsense_haproxy_map_file.test"),
				),
			},
			{ResourceName: "opnsense_haproxy_map_file.test", ImportState: true, ImportStateVerify: true},
			{
				Config: config(fmt.Sprintf(`
  name        = "tfacc-mapfile"
  description = "updated"
  type        = "str"
  content     = "%s.example.com backend_a\n"
`, marker)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_haproxy_map_file.test", "type", "str"),
					testAccCheckHAProxyDataSource("opnsense_haproxy_map_file.test"),
					testAccCheckHAProxyRendered(func(_ string, files map[string]string) error {
						return haproxyExported(files, "mapfiles", marker+".example.com backend_a\n")
					}),
				),
			},
			{
				// The download fails at once (nothing listens on port 1), so
				// OPNsense writes the content behind its fallback note.
				Config: config(fmt.Sprintf(`
  name    = "tfacc-mapfile"
  content = "%s.example.com backend_b\n"
  url     = "http://127.0.0.1:1/tfacc.map"
`, marker)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_haproxy_map_file.test", "url", "http://127.0.0.1:1/tfacc.map"),
					testAccCheckHAProxyDataSource("opnsense_haproxy_map_file.test"),
					testAccCheckHAProxyRendered(func(_ string, files map[string]string) error {
						return haproxyExported(files, "mapfiles",
							"# NOTE: Download failed, this is the fallback content.\n"+marker+".example.com backend_b\n")
					}),
				),
			},
		},
	})
}
