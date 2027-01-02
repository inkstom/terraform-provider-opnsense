package kea_test

import (
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The test VM's agent is disabled on 127.0.0.1:8000; the last step puts that back.
func TestAccKeaCtrlAgentDataSource(t *testing.T) {
	config := func(body string) string {
		return `
resource "opnsense_kea_control_agent" "test" {
  ` + body + `
}

data "opnsense_kea_control_agent" "test" {
  depends_on = [opnsense_kea_control_agent.test]
}
`
	}
	pairs := acctest.DataSourcePairs("opnsense_kea_control_agent", "enabled", "http_host", "http_port")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             `resource "opnsense_kea_control_agent" "test" {}`,
				ResourceName:       "opnsense_kea_control_agent.test",
				ImportState:        true,
				ImportStateId:      "kea_control_agent",
				ImportStatePersist: true,
			},
			{Config: config(`http_port = 8001`), Check: pairs},
			{Config: config(`http_port = 8000`), Check: pairs},
		},
	})
}
