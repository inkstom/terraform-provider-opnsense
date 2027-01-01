package haproxy_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccHAProxyFastCGIApplication(t *testing.T) {
	haproxyPreCheck(t)
	const typ = "opnsense_haproxy_fastcgi_application"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckHAProxyConfig(true, `^fcgi-app tfacc-fcgi`),
		Steps: []resource.TestStep{
			{
				Config: withDataSource(typ, `
  name    = "tfacc-fcgi"
  docroot = "/var/www"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "enabled", "true"),
					resource.TestCheckResourceAttr(typ+".test", "description", ""),
					resource.TestCheckResourceAttr(typ+".test", "keep_connection", "true"),
					resource.TestCheckResourceAttr(typ+".test", "max_requests", "-1"),
					resource.TestCheckResourceAttr(typ+".test", "rule_ids.#", "0"),
					testAccCheckHAProxyDataSource(typ+".test"),
					testAccCheckHAProxyConfig(false, `^fcgi-app tfacc-fcgi$`, `^ docroot /var/www$`, `^ option keep-conn$`),
				),
			},
			{ResourceName: typ + ".test", ImportState: true, ImportStateVerify: true},
			{
				Config: withDataSource(typ, `
  name                  = "tfacc-fcgi2"
  description           = "tfacc test"
  docroot               = "/srv/www"
  index                 = "index.php"
  path_info             = "^(/.+\\.php)(/.*)?$"
  log_stderr            = true
  keep_connection       = false
  get_values            = true
  multiplex_connections = true
  max_requests          = 50`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(typ+".test", "path_info", `^(/.+\.php)(/.*)?$`),
					resource.TestCheckResourceAttr(typ+".test", "max_requests", "50"),
					testAccCheckHAProxyDataSource(typ+".test"),
					testAccCheckHAProxyConfig(false, `^# FastCGI: tfacc-fcgi2 \(tfacc test\)$`, `^ index index.php$`, `^ log-stderr global$`,
						`^ option get-values$`, `^ option mpxs-conns$`, `^ option max-reqs 50$`),
					testAccCheckHAProxyConfig(true, `^ option keep-conn$`),
				),
			},
		},
	})
}
