package ids_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/errs"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const ruleAdjustmentRes = "opnsense_ids_rule_adjustment.test"

// testAccCheckRuleAdjustmentApplied reads get_rule_info for sid, which overlays
// the rule adjustments on the installed rule, the way installRules.py applies them.
func testAccCheckRuleAdjustmentApplied(sid, msg, enabled, action string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		var raw json.RawMessage
		_, err := api.Call(testAccIDSController().Client(), context.Background(),
			api.RPCOpts{BaseEndpoint: "/ids/settings/getRuleInfo", Method: "GET", PathParameters: []string{sid}}, &raw)
		if err != nil {
			return err
		}
		var info struct {
			Msg     string          `json:"msg"`
			Enabled any             `json:"enabled"` // a number or a string, depending on the source
			Action  api.SelectedMap `json:"action"`
		}
		if string(raw) == "[]" {
			return fmt.Errorf("no installed rule with sid %s (is another user defined rule on the box? this test expects none)", sid)
		}
		if err := json.Unmarshal(raw, &info); err != nil {
			return err
		}
		if info.Msg != msg || fmt.Sprint(info.Enabled) != enabled || string(info.Action) != action {
			return fmt.Errorf("rule %s = %s, want msg %q, enabled %q, action %q", sid, raw, msg, enabled, action)
		}
		return nil
	}
}

func testAccCheckRuleAdjustmentDestroyed(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "opnsense_ids_rule_adjustment" {
			continue
		}
		_, err := testAccIDSController().GetPolicyRule(context.Background(), rs.Primary.ID)
		if !errors.Is(err, errs.ErrNotFound) {
			return fmt.Errorf("rule adjustment %s still exists (err %v)", rs.Primary.ID, err)
		}
	}
	return nil
}

// IDS stays disabled. The first steps adjust a SID no installed rule has,
// which OPNsense accepts; the last adjusts the test's user defined rule, the
// first on the box and so SID 4294967294, to show the adjustment reaching a rule.
func TestAccIDSRuleAdjustmentResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckRuleAdjustmentDestroyed,
			testAccCheckUserRuleDestroyed,
		),
		Steps: []resource.TestStep{
			{
				Config: testAccIDSRuleAdjustmentConfig(`
  sid     = 4294967000
  enabled = false
  action  = "drop"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(ruleAdjustmentRes, "sid", "4294967000"),
					resource.TestCheckResourceAttr(ruleAdjustmentRes, "enabled", "false"),
					resource.TestCheckResourceAttr(ruleAdjustmentRes, "action", "drop"),
					testAccIDSRuleAdjustmentDataSourcePairs(),
				),
			},
			{
				ResourceName:      ruleAdjustmentRes,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Every optional attribute unset: OPNsense's defaults.
				Config: testAccIDSRuleAdjustmentConfig(`sid = 4294967001`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(ruleAdjustmentRes, "sid", "4294967001"),
					resource.TestCheckResourceAttr(ruleAdjustmentRes, "enabled", "true"),
					resource.TestCheckResourceAttr(ruleAdjustmentRes, "action", "alert"),
					testAccIDSRuleAdjustmentDataSourcePairs(),
				),
			},
			{
				Config: `
resource "opnsense_ids_user_rule" "test" {
  source      = "192.0.2.10"
  description = "tfacc-rule-adjustment"
}
` + testAccIDSRuleAdjustmentConfig(`
  sid     = 4294967294
  enabled = false
  action  = "drop"

  depends_on = [opnsense_ids_user_rule.test]
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(ruleAdjustmentRes, "sid", "4294967294"),
					testAccCheckRuleAdjustmentApplied("4294967294", "tfacc-rule-adjustment", "0", "drop"),
					testAccIDSRuleAdjustmentDataSourcePairs(),
				),
			},
		},
	})
}

func TestAccIDSRuleAdjustmentDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_ids_rule_adjustment" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}

func testAccIDSRuleAdjustmentDataSourcePairs() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range []string{"id", "sid", "enabled", "action"} {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_ids_rule_adjustment.test", a, ruleAdjustmentRes, a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testAccIDSRuleAdjustmentConfig(attrs string) string {
	return fmt.Sprintf(`
resource "opnsense_ids_rule_adjustment" "test" {
  %s
}

data "opnsense_ids_rule_adjustment" "test" {
  id         = opnsense_ids_rule_adjustment.test.id
  depends_on = [opnsense_ids_rule_adjustment.test]
}
`, attrs)
}
