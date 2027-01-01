package haproxy_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// A user renders into haproxy.conf only through a userlist; the group test
// checks that.
func TestAccHAProxyUser(t *testing.T) {
	haproxyPreCheck(t)

	config := func(body string) string {
		return fmt.Sprintf(`
resource "opnsense_haproxy_user" "test" {
%s
}

data "opnsense_haproxy_user" "test" {
  id = opnsense_haproxy_user.test.id
}
`, body)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(`
  name     = "tfacc-user"
  password = "tfacc-secret-1"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_haproxy_user.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_haproxy_user.test", "description", ""),
					resource.TestCheckResourceAttr("opnsense_haproxy_user.test", "password", "tfacc-secret-1"),
					testAccCheckHAProxyDataSource("opnsense_haproxy_user.test"),
				),
			},
			{ResourceName: "opnsense_haproxy_user.test", ImportState: true, ImportStateVerify: true},
			{
				Config: config(`
  enabled     = false
  name        = "tfacc-user2"
  description = "updated"
  password    = "$6$tfacc$hash"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_haproxy_user.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_haproxy_user.test", "name", "tfacc-user2"),
					resource.TestCheckResourceAttr("opnsense_haproxy_user.test", "password", "$6$tfacc$hash"),
					testAccCheckHAProxyDataSource("opnsense_haproxy_user.test"),
				),
			},
		},
	})
}
