package haproxy_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	sdkacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccHAProxyErrorFile(t *testing.T) {
	haproxyPreCheck(t)

	// Unique per run: the export archive can still hold older runs' files.
	marker := sdkacctest.RandString(10)
	content := func(status string) string {
		return fmt.Sprintf("HTTP/1.0 %s\nCache-Control: no-cache\nContent-Type: text/plain\n\ntfacc %s\n", status, marker)
	}
	config := func(body string) string {
		return fmt.Sprintf(`
resource "opnsense_haproxy_error_file" "test" {
%s
}

data "opnsense_haproxy_error_file" "test" {
  id = opnsense_haproxy_error_file.test.id
}
`, body)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(fmt.Sprintf(`
  name    = "tfacc-errorfile"
  code    = "503"
  content = %q
`, content("503 Service Unavailable"))),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_haproxy_error_file.test", "code", "503"),
					resource.TestCheckResourceAttr("opnsense_haproxy_error_file.test", "description", ""),
					resource.TestCheckResourceAttr("opnsense_haproxy_error_file.test", "content", content("503 Service Unavailable")),
					testAccCheckHAProxyDataSource("opnsense_haproxy_error_file.test"),
					testAccCheckHAProxyRendered(func(_ string, files map[string]string) error {
						return haproxyExported(files, "errorfiles", content("503 Service Unavailable"))
					}),
				),
			},
			{ResourceName: "opnsense_haproxy_error_file.test", ImportState: true, ImportStateVerify: true},
			{
				Config: config(fmt.Sprintf(`
  name        = "tfacc-errorfile2"
  description = "updated"
  code        = "429"
  content     = %q
`, content("429 Too Many Requests"))),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_haproxy_error_file.test", "code", "429"),
					testAccCheckHAProxyDataSource("opnsense_haproxy_error_file.test"),
					testAccCheckHAProxyRendered(func(_ string, files map[string]string) error {
						return haproxyExported(files, "errorfiles", content("429 Too Many Requests"))
					}),
				),
			},
		},
	})
}
