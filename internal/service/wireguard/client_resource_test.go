package wireguard_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAccWireguardClientResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWireguardClientResourceConfig(
					"test-client",
					"ng28gpVw6F9YYsXTdPtfglAsGU1ET+ePrTFDfOzGniw=",
					"10.0.1.2/32",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_wireguard_client.test", "name", "test-client"),
					resource.TestCheckResourceAttr("opnsense_wireguard_client.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_wireguard_client.test", "public_key", "ng28gpVw6F9YYsXTdPtfglAsGU1ET+ePrTFDfOzGniw="),
					resource.TestCheckResourceAttr("opnsense_wireguard_client.test", "tunnel_address.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_wireguard_client.test", "tunnel_address.*", "10.0.1.2/32"),
					resource.TestCheckResourceAttrSet("opnsense_wireguard_client.test", "id"),
				),
			},
			{
				ResourceName:      "opnsense_wireguard_client.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccWireguardClientResourceConfig(
					"test-client-updated",
					"Ls+7gpPwsSkNUc7kJbPUbAVHOE079+ACZBzQLIe7s0k=",
					"10.0.1.3/32",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_wireguard_client.test", "name", "test-client-updated"),
					resource.TestCheckResourceAttr("opnsense_wireguard_client.test", "public_key", "Ls+7gpPwsSkNUc7kJbPUbAVHOE079+ACZBzQLIe7s0k="),
					resource.TestCheckTypeSetElemAttr("opnsense_wireguard_client.test", "tunnel_address.*", "10.0.1.3/32"),
				),
			},
		},
	})
}

func TestAccWireguardClientResource_WithPSK(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWireguardClientResourceWithPSKConfig(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_wireguard_client.test", "name", "test-client-psk"),
					resource.TestCheckResourceAttr("opnsense_wireguard_client.test", "psk", "C+S3B796lTBat+4NnTUHHWk1yvA+0753a0im4U7iNaw="),
				),
			},
		},
	})
}

// private_key exists from OPNsense 26.7.3. Unset keeps the stored key out of
// state and in OPNsense (read through the data source); "" removes it.
func TestAccWireguardClientResource_PrivateKey(t *testing.T) {
	const rs, ds = "opnsense_wireguard_client.test", "data.opnsense_wireguard_client.test"
	const k1, k2 = "iEn5o1vV+ijYQiWXjV9qprTCeOcx2g2VDmMwLcmp5Vk=", "2JUWD6TiFXO8lfecWgBC5jBOO2saNUWkkUxtRi41dUo="
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t); acctest.MinVersionPreCheck(t, "26.7.3") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWireguardClientPrivateKeyConfig(25, `private_key = "`+k1+`"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(rs, "private_key", k1),
					resource.TestCheckResourceAttrPair(ds, "private_key", rs, "private_key"),
				),
			},
			{ResourceName: rs, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccWireguardClientPrivateKeyConfig(25, `private_key = "`+k2+`"`),
				Check:  resource.TestCheckResourceAttr(ds, "private_key", k2),
			},
			{
				Config: testAccWireguardClientPrivateKeyConfig(30, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(rs, "private_key"),
					resource.TestCheckResourceAttr(rs, "keep_alive", "30"),
					resource.TestCheckResourceAttr(ds, "private_key", k2),
				),
			},
			{
				Config: testAccWireguardClientPrivateKeyConfig(30, `private_key = ""`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(rs, "private_key", ""),
					resource.TestCheckResourceAttr(ds, "private_key", ""),
				),
			},
		},
	})
}

// private_key_wo never reaches plan or state; OPNsense stores it.
func TestAccWireguardClientResource_PrivateKeyWriteOnly(t *testing.T) {
	const rs, ds = "opnsense_wireguard_client.test", "data.opnsense_wireguard_client.test"
	const k1, k2 = "iEn5o1vV+ijYQiWXjV9qprTCeOcx2g2VDmMwLcmp5Vk=", "2JUWD6TiFXO8lfecWgBC5jBOO2saNUWkkUxtRi41dUo="
	wo := func(key string, version int) string {
		return fmt.Sprintf("private_key_wo = %q\n  private_key_wo_version = %d", key, version)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t); acctest.MinVersionPreCheck(t, "26.7.3") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_11_0)},
		Steps: []resource.TestStep{
			{
				Config: testAccWireguardClientPrivateKeyConfig(25, wo(k1, 1)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(rs, "private_key"),
					resource.TestCheckNoResourceAttr(rs, "private_key_wo"),
					resource.TestCheckResourceAttr(rs, "private_key_wo_version", "1"),
					resource.TestCheckResourceAttr(ds, "private_key", k1),
				),
			},
			// A new key without a version bump plans nothing.
			{Config: testAccWireguardClientPrivateKeyConfig(25, wo(k2, 1)), PlanOnly: true},
			{
				Config: testAccWireguardClientPrivateKeyConfig(25, wo(k2, 2)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(rs, "private_key"),
					resource.TestCheckResourceAttr(ds, "private_key", k2),
				),
			},
			{
				ResourceName:            rs,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"private_key", "private_key_wo_version"},
			},
		},
	})
}

func testAccWireguardClientPrivateKeyConfig(keepAlive int, extra string) string {
	return fmt.Sprintf(`
resource "opnsense_wireguard_client" "test" {
  name           = "tfacc-privkey-client"
  public_key     = "ng28gpVw6F9YYsXTdPtfglAsGU1ET+ePrTFDfOzGniw="
  tunnel_address = ["192.0.2.12/32"]
  keep_alive     = %d
  %s
}

data "opnsense_wireguard_client" "test" {
  id         = opnsense_wireguard_client.test.id
  depends_on = [opnsense_wireguard_client.test]
}
`, keepAlive, extra)
}

func testAccWireguardClientResourceConfig(name, pubkey, tunnelAddr string) string {
	return `
resource "opnsense_wireguard_client" "test" {
  name           = "` + name + `"
  public_key     = "` + pubkey + `"
  tunnel_address = ["` + tunnelAddr + `"]
}
`
}

func testAccWireguardClientResourceWithPSKConfig() string {
	return `
resource "opnsense_wireguard_client" "test" {
  name           = "test-client-psk"
  public_key     = "jJd2OYHYUlMZH5OizDKftCoam8dl9BAZhdXNDXs4M0c="
  psk            = "C+S3B796lTBat+4NnTUHHWk1yvA+0753a0im4U7iNaw="
  tunnel_address = ["10.0.1.4/32"]
}
`
}

// Updating a client must keep it attached to its server (#188). OPNsense stores the
// link on the client, so a client update that drops it empties the server's peers,
// which the refresh after the update step shows as a non-empty plan.
func TestAccWireguardClientResource_UpdateKeepsServer(t *testing.T) {
	cfg := func(addrs string) string {
		return `
resource "opnsense_wireguard_client" "test" {
  name           = "tfacc-keep-server-client"
  public_key     = "ng28gpVw6F9YYsXTdPtfglAsGU1ET+ePrTFDfOzGniw="
  tunnel_address = [` + addrs + `]
}

resource "opnsense_wireguard_server" "test" {
  name           = "tfacc-keep-server"
  private_key    = "iD8W5IupKNnbt18tFt9PxpTLlBeBu+yxEUseLQT3OVQ="
  public_key     = "N6z94WfQPp2uLMs2uPA2CASRZBdPXUCJcZyrFufTkVE="
  tunnel_address = ["10.0.19.1/24"]
  port           = 51822
  peers          = [opnsense_wireguard_client.test.id]
}`
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: cfg(`"10.0.19.2/32"`)},
			{
				Config: cfg(`"10.0.19.2/32", "10.0.19.3/32"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_wireguard_client.test", "tunnel_address.#", "2"),
					resource.TestCheckResourceAttr("opnsense_wireguard_server.test", "peers.#", "1"),
				),
			},
		},
	})
}
