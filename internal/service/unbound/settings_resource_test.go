package unbound_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// TestAccUnboundSettingsResource tests the singleton unbound settings resource.
//
// Because this resource blocks creation (terraform import must be used instead),
// the test begins with an import step rather than an apply step.
//
// The general block is always included explicitly in test configs with the actual
// upstream values (enabled=true, local_zone_type="transparent"). This prevents
// the schema's objectdefault from overriding the imported state with Default values
// that differ from the live OPNsense configuration.
func TestAccUnboundSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Import the singleton resource. Create is blocked, so we must import first.
			{
				Config:             testAccSettingsResourceConfig(false, false, false),
				ResourceName:       "opnsense_unbound_settings.settings",
				ImportState:        true,
				ImportStateId:      "unbound_settings",
				ImportStatePersist: true,
			},
			// Apply the baseline config and verify key attributes round-trip correctly.
			{
				Config: testAccSettingsResourceConfig(false, false, false) + settingsDataSourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					settingsDataSourcePairs,
					resource.TestCheckResourceAttr("opnsense_unbound_settings.settings", "id", "unbound_settings"),
					resource.TestCheckResourceAttr("opnsense_unbound_settings.settings", "general.enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_unbound_settings.settings", "advanced.hide_identity", "false"),
					resource.TestCheckResourceAttr("opnsense_unbound_settings.settings", "advanced.hide_version", "false"),
					resource.TestCheckResourceAttr("opnsense_unbound_settings.settings", "advanced.logging.log_queries", "false"),
				),
			},
			// Update safe settings and verify changes are applied upstream.
			{
				Config: testAccSettingsResourceConfig(true, true, true) + settingsDataSourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					settingsDataSourcePairs,
					resource.TestCheckResourceAttr("opnsense_unbound_settings.settings", "id", "unbound_settings"),
					resource.TestCheckResourceAttr("opnsense_unbound_settings.settings", "advanced.hide_identity", "true"),
					resource.TestCheckResourceAttr("opnsense_unbound_settings.settings", "advanced.hide_version", "true"),
					resource.TestCheckResourceAttr("opnsense_unbound_settings.settings", "advanced.logging.log_queries", "true"),
				),
			},
			// Restore settings and verify.
			{
				Config: testAccSettingsResourceConfig(false, false, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_unbound_settings.settings", "advanced.hide_identity", "false"),
					resource.TestCheckResourceAttr("opnsense_unbound_settings.settings", "advanced.hide_version", "false"),
					resource.TestCheckResourceAttr("opnsense_unbound_settings.settings", "advanced.logging.log_queries", "false"),
				),
			},
			// Delete testing: automatically removes from state only (no upstream change).
		},
	})
}

// TestAccUnboundSettingsResource_statsBelowNxDomain sets enable_statistics and
// below_nxdomain away from the OPNsense defaults, checks that dropping them from
// config keeps the firewall's values without a diff, also while another setting
// changes, then restores the defaults.
func TestAccUnboundSettingsResource_statsBelowNxDomain(t *testing.T) {
	const name = "opnsense_unbound_settings.settings"
	config := func(general, advanced string) string {
		return `
resource "opnsense_unbound_settings" "settings" {
  general = {
    enabled         = true
    local_zone_type = "transparent"
    ` + general + `
  }

  advanced = {
    ` + advanced + `
  }
}
`
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             config("", ""),
				ResourceName:       name,
				ImportState:        true,
				ImportStateId:      "unbound_settings",
				ImportStatePersist: true,
			},
			{
				Config: config("enable_statistics = true", "below_nxdomain = false"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "general.enable_statistics", "true"),
					resource.TestCheckResourceAttr(name, "advanced.below_nxdomain", "false"),
				),
			},
			{
				Config: config("", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "general.enable_statistics", "true"),
					resource.TestCheckResourceAttr(name, "advanced.below_nxdomain", "false"),
				),
			},
			// Changing another setting must leave both values alone.
			{
				Config: config("", "hide_identity = true"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue(name, tfjsonpath.New("general").AtMapKey("enable_statistics"), knownvalue.Bool(true)),
						plancheck.ExpectKnownValue(name, tfjsonpath.New("advanced").AtMapKey("below_nxdomain"), knownvalue.Bool(false)),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "advanced.hide_identity", "true"),
					resource.TestCheckResourceAttr(name, "general.enable_statistics", "true"),
					resource.TestCheckResourceAttr(name, "advanced.below_nxdomain", "false"),
				),
			},
			{
				Config: config("enable_statistics = false", "below_nxdomain = true"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "general.enable_statistics", "false"),
					resource.TestCheckResourceAttr(name, "advanced.below_nxdomain", "true"),
				),
			},
		},
	})
}

// TestAccUnboundSettingsResource_safeSearchProviders sets safesearch_providers,
// checks that dropping it from config keeps the firewall's value (also while
// another setting changes), asks Unbound for the Bing SafeSearch redirect, and
// clears it again.
func TestAccUnboundSettingsResource_safeSearchProviders(t *testing.T) {
	const name = "opnsense_unbound_settings.settings"
	config := func(general, advanced string) string {
		return `
resource "opnsense_unbound_settings" "settings" {
  general = {
    enabled         = true
    local_zone_type = "transparent"
    ` + general + `
  }

  advanced = {
    ` + advanced + `
  }
}
`
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7.11") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             config("", ""),
				ResourceName:       name,
				ImportState:        true,
				ImportStateId:      "unbound_settings",
				ImportStatePersist: true,
			},
			{
				Config: config(`safesearch_providers = ["bing", "youtube"]`, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "general.safesearch_providers.#", "2"),
					resource.TestCheckTypeSetElemAttr(name, "general.safesearch_providers.*", "bing"),
					resource.TestCheckTypeSetElemAttr(name, "general.safesearch_providers.*", "youtube"),
					testAccCheckDNSAnswer("bing.com", "A", "CNAME\tstrict.bing.com.", true),
				),
			},
			{
				Config:           config("", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
			{
				Config: config("", "hide_identity = true"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue(name, tfjsonpath.New("general").AtMapKey("safesearch_providers"),
							knownvalue.SetExact([]knownvalue.Check{knownvalue.StringExact("bing"), knownvalue.StringExact("youtube")})),
					},
				},
				Check: resource.TestCheckResourceAttr(name, "general.safesearch_providers.#", "2"),
			},
			{
				Config: config("safesearch_providers = []", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "general.safesearch_providers.#", "0"),
					resource.TestCheckResourceAttr(name, "advanced.hide_identity", "false"),
					testAccCheckDNSAnswer("bing.com", "A", "CNAME\tstrict.bing.com.", false),
				),
			},
		},
	})
}

// TestAccUnboundSettingsResource_CreateBlocked verifies that attempting to create
// this singleton resource without importing it first returns a clear error.
func TestAccUnboundSettingsResource_CreateBlocked(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccSettingsResourceConfigMinimal(),
				ExpectError: regexp.MustCompile("Cannot Create Singleton Resource"),
			},
		},
	})
}

// testAccSettingsResourceConfig returns a resource config that always explicitly
// sets the general block with the actual upstream values on the test VM
// (enabled=true, local_zone_type="transparent"). This prevents objectdefault from
// overriding imported state with schema defaults that differ from the live config.
//
// The advanced block sets safe-to-toggle fields so the test can verify round-trip
// updates without disrupting the DNS service.
func testAccSettingsResourceConfig(hideIdentity, hideVersion, logQueries bool) string {
	return `
resource "opnsense_unbound_settings" "settings" {
  general = {
    enabled         = true
    local_zone_type = "transparent"
  }

  advanced = {
    hide_identity = ` + boolStr(hideIdentity) + `
    hide_version  = ` + boolStr(hideVersion) + `

    logging = {
      log_queries = ` + boolStr(logQueries) + `
    }
  }
}
`
}

// The singleton data source reads after the resource has applied.
const settingsDataSourceConfig = `
data "opnsense_unbound_settings" "test" {
  depends_on = [opnsense_unbound_settings.settings]
}
`

// settingsDataSourcePairs pairs every data source attribute with the resource.
func settingsDataSourcePairs(s *terraform.State) error {
	ds, ok := s.RootModule().Resources["data.opnsense_unbound_settings.test"]
	if !ok {
		return fmt.Errorf("data.opnsense_unbound_settings.test not found in state")
	}
	var checks []resource.TestCheckFunc
	for k := range ds.Primary.Attributes {
		if k != "%" {
			checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_unbound_settings.test", k, "opnsense_unbound_settings.settings", k))
		}
	}
	if len(checks) < 50 {
		return fmt.Errorf("only %d data source attributes in state", len(checks))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)(s)
}

// testAccSettingsResourceConfigMinimal is used only by TestAccUnboundSettingsResource_CreateBlocked
// to verify that attempting to create (rather than import) the singleton fails.
func testAccSettingsResourceConfigMinimal() string {
	return `
resource "opnsense_unbound_settings" "settings" {}
`
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
