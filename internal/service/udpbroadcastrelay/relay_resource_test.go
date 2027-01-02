package udpbroadcastrelay_test

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const relayRes = "opnsense_udp_broadcast_relay.test"

func relayPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set")
	}
	acctest.PluginPreCheck(t, "os-udpbroadcastrelay", "/api/udpbroadcastrelay/settings/get")
}

// relayAPIGet calls the OPNsense API directly, for checks the provider can't make.
func relayAPIGet(path string) (map[string]any, error) {
	req, err := http.NewRequest(http.MethodGet, os.Getenv("OPNSENSE_URI")+"/api/"+path, nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(os.Getenv("OPNSENSE_API_KEY"), os.Getenv("OPNSENSE_API_SECRET"))
	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true"},
	}}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	out := map[string]any{}
	return out, json.NewDecoder(resp.Body).Decode(&out)
}

// testAccCheckRelayProcess checks the relay's process through the plugin's
// status endpoint, which answers "OK" while the instance runs.
func testAccCheckRelayProcess(running bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[relayRes]
		if !ok {
			return fmt.Errorf("%s not found in state", relayRes)
		}
		res, err := relayAPIGet("udpbroadcastrelay/service/status/" + rs.Primary.ID)
		if err != nil {
			return err
		}
		if (res["result"] == "OK") != running {
			return fmt.Errorf("relay status is %v, want running=%t", res["result"], running)
		}
		return nil
	}
}

// testAccCheckRelayDestroy checks that no test relay is left behind.
func testAccCheckRelayDestroy(*terraform.State) error {
	res, err := relayAPIGet("udpbroadcastrelay/settings/search_relay")
	if err != nil {
		return err
	}
	rows, _ := res["rows"].([]any)
	for _, r := range rows {
		if row, _ := r.(map[string]any); row["InstanceID"] == "61" || row["InstanceID"] == "62" {
			return fmt.Errorf("relay %v still exists", row["uuid"])
		}
	}
	return nil
}

// testAccRelayDataSourcePair pairs every attribute in the data source's state
// (set elements included) with the resource.
func testAccRelayDataSourcePair(s *terraform.State) error {
	ds, ok := s.RootModule().Resources["data."+relayRes]
	if !ok {
		return fmt.Errorf("data.%s not found in state", relayRes)
	}
	var checks []resource.TestCheckFunc
	for k := range ds.Primary.Attributes {
		if k != "%" {
			checks = append(checks, resource.TestCheckResourceAttrPair("data."+relayRes, k, relayRes, k))
		}
	}
	if len(checks) < 9 {
		return fmt.Errorf("data source state has only %d attributes", len(checks))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)(s)
}

// testAccRelayConfig assigns the spare NICs vtnet1 and vtnet2 (never vtnet0,
// the management NIC) with documentation addresses, since a relay needs two
// interfaces.
func testAccRelayConfig(body string) string {
	return `
resource "opnsense_interfaces_assignment" "relay_a" {
  device       = "vtnet1"
  description  = "TFACCUBRA"
  ipv4_type    = "staticv4"
  ipv4_address = "192.0.2.1/28"
}

resource "opnsense_interfaces_assignment" "relay_b" {
  device       = "vtnet2"
  description  = "TFACCUBRB"
  ipv4_type    = "staticv4"
  ipv4_address = "198.51.100.1/28"
}

resource "opnsense_udp_broadcast_relay" "test" {
  interfaces = [opnsense_interfaces_assignment.relay_a.id, opnsense_interfaces_assignment.relay_b.id]
` + body + `
}

data "opnsense_udp_broadcast_relay" "test" {
  id = opnsense_udp_broadcast_relay.test.id
}
`
}

// Interface assignment over the API needs OPNsense 26.7.7, so this test skips
// on older versions.
func TestAccUdpBroadcastRelayResource(t *testing.T) {
	relayPreCheck(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7.7") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckRelayDestroy,
		Steps: []resource.TestStep{
			{
				// Every optional attribute omitted: defaults must read back without a diff.
				Config: testAccRelayConfig(`
  listen_port = 1900
  instance_id = 61
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(relayRes, "enabled", "true"),
					resource.TestCheckResourceAttr(relayRes, "interfaces.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(relayRes, "interfaces.*", "opnsense_interfaces_assignment.relay_a", "id"),
					resource.TestCheckResourceAttr(relayRes, "multicast_addresses.#", "0"),
					resource.TestCheckResourceAttr(relayRes, "source_address", ""),
					resource.TestCheckResourceAttr(relayRes, "listen_port", "1900"),
					resource.TestCheckResourceAttr(relayRes, "instance_id", "61"),
					resource.TestCheckResourceAttr(relayRes, "use_ttl_for_id", "false"),
					resource.TestCheckResourceAttr(relayRes, "description", ""),
					testAccRelayDataSourcePair,
					testAccCheckRelayProcess(true),
				),
			},
			{ResourceName: relayRes, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccRelayConfig(`
  enabled             = false
  multicast_addresses = ["239.255.255.250", "224.0.0.251"]
  source_address      = "1.1.1.1"
  listen_port         = 5353
  instance_id         = 62
  use_ttl_for_id      = true
  description         = "tfacc relay"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(relayRes, "enabled", "false"),
					resource.TestCheckResourceAttr(relayRes, "multicast_addresses.#", "2"),
					resource.TestCheckTypeSetElemAttr(relayRes, "multicast_addresses.*", "224.0.0.251"),
					resource.TestCheckResourceAttr(relayRes, "source_address", "1.1.1.1"),
					resource.TestCheckResourceAttr(relayRes, "listen_port", "5353"),
					resource.TestCheckResourceAttr(relayRes, "instance_id", "62"),
					resource.TestCheckResourceAttr(relayRes, "use_ttl_for_id", "true"),
					resource.TestCheckResourceAttr(relayRes, "description", "tfacc relay"),
					testAccRelayDataSourcePair,
					testAccCheckRelayProcess(false),
				),
			},
		},
	})
}

func TestAccUdpBroadcastRelayDataSource_NotFound(t *testing.T) {
	relayPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_udp_broadcast_relay" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}
