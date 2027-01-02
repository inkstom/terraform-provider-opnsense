package trust_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// TestAccTrustSettingsResource tests the singleton trust settings resource.
// Because this resource blocks creation, the test begins with an import step.
func TestAccTrustSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             testAccTrustSettingsResourceConfig(false, false),
				ResourceName:       "opnsense_trust_settings.test",
				ImportState:        true,
				ImportStateId:      "trust_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccTrustSettingsResourceConfig(false, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "id", "trust_settings"),
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "install_crls", "false"),
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "fetch_crls", "false"),
				),
			},
			{
				Config: testAccTrustSettingsResourceConfig(true, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "store_intermediate_certs", "true"),
				),
			},
			// TLS policy.
			{
				Config: testAccTrustSettingsResourceConfig(true, false, testAccTrustSettingsTLS),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "ciphersuites.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_trust_settings.test", "ciphersuites.*", "TLS_AES_256_GCM_SHA384"),
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "signature_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_trust_settings.test", "signature_algorithms.*", "RSA+SHA256"),
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "groups.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_trust_settings.test", "groups.*", "X25519"),
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "min_protocol", "TLSv1.2"),
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "min_protocol_dtls", "DTLSv1"),
				),
			},
			// Unset TLS attributes keep the stored values while something else changes.
			{
				Config: testAccTrustSettingsResourceConfig(false, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue("opnsense_trust_settings.test", tfjsonpath.New("min_protocol"), knownvalue.StringExact("TLSv1.2")),
						plancheck.ExpectKnownValue("opnsense_trust_settings.test", tfjsonpath.New("groups"), knownvalue.SetExact([]knownvalue.Check{knownvalue.StringExact("X25519")})),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "store_intermediate_certs", "false"),
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "ciphersuites.#", "1"),
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "min_protocol_dtls", "DTLSv1"),
				),
			},
			// Restore original state
			{
				Config: testAccTrustSettingsResourceConfig(false, false, testAccTrustSettingsTLSCleared),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "store_intermediate_certs", "false"),
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "ciphersuites.#", "0"),
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "signature_algorithms.#", "0"),
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "groups.#", "0"),
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "min_protocol", ""),
					resource.TestCheckResourceAttr("opnsense_trust_settings.test", "min_protocol_dtls", ""),
				),
			},
		},
	})
}

const testAccTrustSettingsTLS = `
  ciphersuites              = ["TLS_AES_256_GCM_SHA384"]
  signature_algorithms      = ["ECDSA+SHA256", "RSA+SHA256"]
  groups                    = ["X25519"]
  min_protocol              = "TLSv1.2"
  min_protocol_dtls         = "DTLSv1"`

const testAccTrustSettingsTLSCleared = `
  ciphersuites              = []
  signature_algorithms      = []
  groups                    = []
  min_protocol              = ""
  min_protocol_dtls         = ""`

// TestAccTrustSettingsResource_CreateBlocked verifies that attempting to create
// this singleton resource without importing it first returns a clear error.
func TestAccTrustSettingsResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_trust_settings" "test" {}`,
				ExpectError: regexp.MustCompile("Import Required"),
			},
		},
	})
}

// extra is appended inside the resource block.
func testAccTrustSettingsResourceConfig(storeIntermediateCerts, fetchCrls bool, extra ...string) string {
	return `
resource "opnsense_trust_settings" "test" {
  store_intermediate_certs  = ` + boolStr(storeIntermediateCerts) + `
  install_crls              = false
  fetch_crls                = ` + boolStr(fetchCrls) + `
  enable_legacy_sect        = true
  enable_config_constraints = false` + strings.Join(extra, "") + `
}
`
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func TestAccTrustSettingsDataSource(t *testing.T) {
	const rs, ds = "opnsense_trust_settings.test", "data.opnsense_trust_settings.test"
	config := testAccTrustSettingsResourceConfig(true, false) + `
data "opnsense_trust_settings" "test" {
  depends_on = [opnsense_trust_settings.test]
}
`
	checks := []resource.TestCheckFunc{resource.TestCheckResourceAttr(ds, "store_intermediate_certs", "true")}
	for _, a := range []string{"id", "store_intermediate_certs", "install_crls", "fetch_crls", "enable_legacy_sect", "enable_config_constraints", "cipher_string", "ciphersuites", "signature_algorithms", "groups", "min_protocol", "min_protocol_dtls"} {
		checks = append(checks, resource.TestCheckResourceAttrPair(ds, a, rs, a))
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             testAccTrustSettingsResourceConfig(false, false),
				ResourceName:       rs,
				ImportState:        true,
				ImportStateId:      "trust_settings",
				ImportStatePersist: true,
			},
			{
				Config: config,
				Check:  resource.ComposeAggregateTestCheckFunc(checks...),
			},
			// Restore the default.
			{
				Config: testAccTrustSettingsResourceConfig(false, false),
				Check:  resource.TestCheckResourceAttr(rs, "store_intermediate_certs", "false"),
			},
		},
	})
}
