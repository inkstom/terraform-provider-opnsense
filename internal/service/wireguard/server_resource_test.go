package wireguard_test

import (
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccWireguardServerResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWireguardServerResourceConfig(
					"test-server",
					"iEn5o1vV+ijYQiWXjV9qprTCeOcx2g2VDmMwLcmp5Vk=",
					"jJd2OYHYUlMZH5OizDKftCoam8dl9BAZhdXNDXs4M0c=",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "name", "test-server"),
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "public_key", "jJd2OYHYUlMZH5OizDKftCoam8dl9BAZhdXNDXs4M0c="),
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "private_key", "iEn5o1vV+ijYQiWXjV9qprTCeOcx2g2VDmMwLcmp5Vk="),
					resource.TestCheckResourceAttrSet("opnsense_wireguard_server.test", "id"),
					resource.TestCheckResourceAttrSet("opnsense_wireguard_server.test", "instance"),
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "endpoint", ""),
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "peer_dns.#", "0"),
				),
			},
			{
				ResourceName:            "opnsense_wireguard_server.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"private_key"},
			},
			{
				Config: testAccWireguardServerResourceConfig(
					"test-server-updated",
					"2JUWD6TiFXO8lfecWgBC5jBOO2saNUWkkUxtRi41dUo=",
					"Ls+7gpPwsSkNUc7kJbPUbAVHOE079+ACZBzQLIe7s0k=",
					`endpoint = "vpn.example.com:51820"
  peer_dns = ["2001:db8::53", "192.0.2.53"]`,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "name", "test-server-updated"),
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "public_key", "Ls+7gpPwsSkNUc7kJbPUbAVHOE079+ACZBzQLIe7s0k="),
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "endpoint", "vpn.example.com:51820"),
					// Not sorted: the generated peer config lists DNS servers in this order.
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "peer_dns.0", "2001:db8::53"),
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "peer_dns.1", "192.0.2.53"),
				),
			},
			{
				Config: testAccWireguardServerResourceConfig(
					"test-server-updated",
					"2JUWD6TiFXO8lfecWgBC5jBOO2saNUWkkUxtRi41dUo=",
					"Ls+7gpPwsSkNUc7kJbPUbAVHOE079+ACZBzQLIe7s0k=",
					`endpoint = ""
  peer_dns = []`,
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "endpoint", ""),
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "peer_dns.#", "0"),
				),
			},
		},
	})
}

// allowed_ips exists from OPNsense 26.7.3. Dropping the peer generator attributes
// from the config while the name changes must keep the stored values.
func TestAccWireguardServerResource_PeerGenerator(t *testing.T) {
	const rs = "opnsense_wireguard_server.test"
	config := func(name, extra string) string {
		return testAccWireguardServerResourceConfig(name,
			"iD8W5IupKNnbt18tFt9PxpTLlBeBu+yxEUseLQT3OVQ=",
			"N6z94WfQPp2uLMs2uPA2CASRZBdPXUCJcZyrFufTkVE=", extra) + `
data "opnsense_wireguard_server" "test" {
  id         = opnsense_wireguard_server.test.id
  depends_on = [opnsense_wireguard_server.test]
}
`
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t); acctest.MinVersionPreCheck(t, "26.7.3") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("tfacc-peergen", `endpoint    = "vpn.example.com:51820"
  peer_dns    = ["192.0.2.53"]
  allowed_ips = ["0.0.0.0/0", "::/0"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckTypeSetElemAttr(rs, "allowed_ips.*", "::/0"),
					resource.TestCheckTypeSetElemAttr("data."+rs, "allowed_ips.*", "0.0.0.0/0"),
					resource.TestCheckResourceAttrPair("data."+rs, "allowed_ips.#", rs, "allowed_ips.#"),
					resource.TestCheckResourceAttrPair("data."+rs, "endpoint", rs, "endpoint"),
					resource.TestCheckResourceAttrPair("data."+rs, "peer_dns.0", rs, "peer_dns.0"),
				),
			},
			{
				ResourceName:            rs,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"private_key"},
			},
			{
				Config: config("tfacc-peergen-unset", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue(rs, tfjsonpath.New("allowed_ips"), knownvalue.SetExact([]knownvalue.Check{knownvalue.StringExact("0.0.0.0/0"), knownvalue.StringExact("::/0")})),
						plancheck.ExpectKnownValue(rs, tfjsonpath.New("peer_dns"), knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact("192.0.2.53")})),
						plancheck.ExpectKnownValue(rs, tfjsonpath.New("endpoint"), knownvalue.StringExact("vpn.example.com:51820")),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(rs, "name", "tfacc-peergen-unset"),
					resource.TestCheckResourceAttr("data."+rs, "allowed_ips.#", "2"),
					resource.TestCheckResourceAttr("data."+rs, "peer_dns.0", "192.0.2.53"),
				),
			},
			{
				Config: config("tfacc-peergen-unset", `allowed_ips = []`),
				Check:  resource.TestCheckResourceAttr("data."+rs, "allowed_ips.#", "0"),
			},
		},
	})
}

func TestAccWireguardServerResource_WithTunnelAddress(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWireguardServerResourceWithTunnelConfig(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "name", "test-tunnel-server"),
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "tunnel_address.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_wireguard_server.test", "tunnel_address.*", "10.0.0.1/24"),
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "port", "51820"),
				),
			},
		},
	})
}

// OPNsense installs no routes at all for a server with disable_routes and no gateway, as a
// road-warrior server whose peers sit inside its own tunnel subnet needs.
func TestAccWireguardServerResource_DisableRoutesWithoutGateway(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWireguardServerResourceDisableRoutesConfig(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "disable_routes", "true"),
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "gateway", ""),
				),
			},
			{
				ResourceName:            "opnsense_wireguard_server.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"private_key"},
			},
		},
	})
}

// extra is appended inside the resource block.
func testAccWireguardServerResourceConfig(name, privkey, pubkey string, extra ...string) string {
	return `
resource "opnsense_wireguard_server" "test" {
  name        = "` + name + `"
  private_key = "` + privkey + `"
  public_key  = "` + pubkey + `"
  ` + strings.Join(extra, "") + `
}
`
}

func testAccWireguardServerResourceWithTunnelConfig() string {
	return `
resource "opnsense_wireguard_server" "test" {
  name           = "test-tunnel-server"
  private_key    = "iD8W5IupKNnbt18tFt9PxpTLlBeBu+yxEUseLQT3OVQ="
  public_key     = "N6z94WfQPp2uLMs2uPA2CASRZBdPXUCJcZyrFufTkVE="
  tunnel_address = ["10.0.0.1/24"]
  port           = 51820
}
`
}

func testAccWireguardServerResourceDisableRoutesConfig() string {
	return `
resource "opnsense_wireguard_server" "test" {
  name           = "test-noroutes-server"
  private_key    = "iD8W5IupKNnbt18tFt9PxpTLlBeBu+yxEUseLQT3OVQ="
  public_key     = "N6z94WfQPp2uLMs2uPA2CASRZBdPXUCJcZyrFufTkVE="
  tunnel_address = ["10.0.0.1/24"]
  disable_routes = true
}
`
}
