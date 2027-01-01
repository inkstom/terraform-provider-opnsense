package haproxy_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccHAProxyGroup(t *testing.T) {
	haproxyPreCheck(t)

	config := func(body string) string {
		return fmt.Sprintf(`
resource "opnsense_haproxy_user" "one" {
  name     = "tfacc-member1"
  password = "tfacc-secret-1"
}

resource "opnsense_haproxy_user" "two" {
  name     = "tfacc-member2"
  password = "$6$tfacc$hash"
}

resource "opnsense_haproxy_group" "test" {
%s
}

data "opnsense_haproxy_group" "test" {
  id = opnsense_haproxy_group.test.id
}
`, body)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(`  name = "tfacc-group"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_haproxy_group.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_haproxy_group.test", "description", ""),
					resource.TestCheckResourceAttr("opnsense_haproxy_group.test", "members.#", "0"),
					resource.TestCheckResourceAttr("opnsense_haproxy_group.test", "add_userlist", "false"),
					testAccCheckHAProxyDataSource("opnsense_haproxy_group.test"),
					testAccCheckHAProxyRendered(func(conf string, _ map[string]string) error {
						if haproxyConfContains(conf, "userlist tfaccgroup") == nil {
							return fmt.Errorf("userlist rendered without add_userlist")
						}
						return nil
					}),
				),
			},
			{ResourceName: "opnsense_haproxy_group.test", ImportState: true, ImportStateVerify: true},
			{
				Config: config(`
  name         = "tfacc-group"
  description  = "updated"
  members      = [opnsense_haproxy_user.one.id, opnsense_haproxy_user.two.id]
  add_userlist = true
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_haproxy_group.test", "members.#", "2"),
					resource.TestCheckTypeSetElemAttrPair("opnsense_haproxy_group.test", "members.*", "opnsense_haproxy_user.one", "id"),
					resource.TestCheckTypeSetElemAttrPair("opnsense_haproxy_group.test", "members.*", "opnsense_haproxy_user.two", "id"),
					resource.TestCheckResourceAttr("opnsense_haproxy_group.test", "add_userlist", "true"),
					testAccCheckHAProxyDataSource("opnsense_haproxy_group.test"),
					testAccCheckHAProxyRendered(func(conf string, _ map[string]string) error {
						return haproxyConfContains(conf,
							"userlist tfaccgroup",
							"user tfacc-member1 insecure-password tfacc-secret-1",
							"user tfacc-member2 password $6$tfacc$hash",
						)
					}),
				),
			},
		},
	})
}
