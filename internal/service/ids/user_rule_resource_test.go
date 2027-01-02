package ids_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/errs"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const userRuleRes = "opnsense_ids_user_rule.test"

// testAccRenderedUserRule finds the rule OPNsense rendered to OPNsense.rules
// for msg, through get_rule_info (the installed rule cache, which reads that
// file). User rules get SIDs 4294967294 downwards by position, so it walks as
// many SIDs as there are user rules. It returns nil when none matches.
func testAccRenderedUserRule(msg string) (map[string]any, error) {
	ctx := context.Background()
	c := testAccIDSController().Client()
	var list struct {
		Total int `json:"total"`
	}
	if _, err := api.Call(c, ctx, api.RPCOpts{BaseEndpoint: "/ids/settings/searchUserRule", Method: "GET"}, &list); err != nil {
		return nil, err
	}
	for i := 1; i <= list.Total; i++ {
		sid := strconv.FormatUint(4294967295-uint64(i), 10)
		var raw json.RawMessage
		if _, err := api.Call(c, ctx, api.RPCOpts{BaseEndpoint: "/ids/settings/getRuleInfo", Method: "GET", PathParameters: []string{sid}}, &raw); err != nil {
			return nil, err
		}
		var info map[string]any
		// get_rule_info answers [] for a SID with no installed rule (a disabled user rule).
		if string(raw) == "[]" {
			continue
		}
		if err := json.Unmarshal(raw, &info); err != nil {
			return nil, err
		}
		if info["msg"] == msg {
			return info, nil
		}
	}
	return nil, nil
}

func testAccCheckUserRuleRendered(msg, action string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		info, err := testAccRenderedUserRule(msg)
		if err != nil {
			return err
		}
		if info == nil {
			return fmt.Errorf("no installed rule with msg %q", msg)
		}
		// action_default is the action written in the rule file (action is the web UI's option list).
		if info["source"] != "OPNsense.rules" || info["action_default"] != action {
			return fmt.Errorf("installed rule = %v, want source OPNsense.rules and action_default %q", info, action)
		}
		return nil
	}
}

func testAccCheckUserRuleNotRendered(msg string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		info, err := testAccRenderedUserRule(msg)
		if err != nil || info != nil {
			return fmt.Errorf("rule with msg %q still installed: %v (err %v)", msg, info, err)
		}
		return nil
	}
}

func testAccCheckUserRuleDestroyed(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "opnsense_ids_user_rule" {
			continue
		}
		_, err := testAccIDSController().GetUserRule(context.Background(), rs.Primary.ID)
		if !errors.Is(err, errs.ErrNotFound) {
			return fmt.Errorf("user rule %s still exists (err %v)", rs.Primary.ID, err)
		}
	}
	return nil
}

// IDS stays disabled: reconfigure still renders OPNsense.rules, which the
// installed rule cache reads, and starts nothing.
func TestAccIDSUserRuleResource(t *testing.T) {
	const fingerprint = "B5:E1:B3:70:5E:7C:FF:EB:92:C4:29:E5:5B:AC:2F:AE:70:17:E9:9E"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckUserRuleDestroyed,
			testAccCheckUserRuleNotRendered("tfacc-user-rule"),
			testAccCheckUserRuleNotRendered("tfacc-user-rule-min"),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccIDSUserRuleConfig(fmt.Sprintf(`
  source      = "192.0.2.10"
  destination = "198.51.100.0/24"
  fingerprint = %q
  action      = "drop"
  bypass      = true
  description = "tfacc-user-rule"
`, fingerprint)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(userRuleRes, "enabled", "true"),
					resource.TestCheckResourceAttr(userRuleRes, "source", "192.0.2.10"),
					resource.TestCheckResourceAttr(userRuleRes, "destination", "198.51.100.0/24"),
					resource.TestCheckResourceAttr(userRuleRes, "fingerprint", fingerprint),
					resource.TestCheckResourceAttr(userRuleRes, "action", "drop"),
					resource.TestCheckResourceAttr(userRuleRes, "bypass", "true"),
					resource.TestCheckResourceAttr(userRuleRes, "description", "tfacc-user-rule"),
					testAccCheckUserRuleRendered("tfacc-user-rule", "drop"),
					testAccIDSUserRuleDataSourcePairs(),
				),
			},
			{
				ResourceName:      userRuleRes,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Every optional attribute unset: OPNsense's defaults.
				Config: testAccIDSUserRuleConfig(`description = "tfacc-user-rule-min"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(userRuleRes, "enabled", "true"),
					resource.TestCheckResourceAttr(userRuleRes, "source", ""),
					resource.TestCheckResourceAttr(userRuleRes, "destination", ""),
					resource.TestCheckResourceAttr(userRuleRes, "fingerprint", ""),
					resource.TestCheckResourceAttr(userRuleRes, "action", "alert"),
					resource.TestCheckResourceAttr(userRuleRes, "bypass", "false"),
					testAccCheckUserRuleRendered("tfacc-user-rule-min", "alert"),
					testAccCheckUserRuleNotRendered("tfacc-user-rule"),
					testAccIDSUserRuleDataSourcePairs(),
				),
			},
			{
				// A disabled rule stays in the config but is not rendered.
				Config: testAccIDSUserRuleConfig(`
  enabled     = false
  action      = "pass"
  description = "tfacc-user-rule-min"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(userRuleRes, "enabled", "false"),
					resource.TestCheckResourceAttr(userRuleRes, "action", "pass"),
					testAccCheckUserRuleNotRendered("tfacc-user-rule-min"),
					testAccIDSUserRuleDataSourcePairs(),
				),
			},
		},
	})
}

func TestAccIDSUserRuleResource_InvalidDescription(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `resource "opnsense_ids_user_rule" "test" { description = "tfacc \"quoted\"" }`,
				ExpectError: regexp.MustCompile(`does\s+not\s+escape\s+them`),
			},
		},
	})
}

func TestAccIDSUserRuleDataSource_NotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "opnsense_ids_user_rule" "test" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}

func testAccIDSUserRuleDataSourcePairs() resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for _, a := range []string{"id", "enabled", "source", "destination", "fingerprint", "action", "bypass", "description"} {
		checks = append(checks, resource.TestCheckResourceAttrPair("data.opnsense_ids_user_rule.test", a, userRuleRes, a))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testAccIDSUserRuleConfig(attrs string) string {
	return fmt.Sprintf(`
resource "opnsense_ids_user_rule" "test" {
  %s
}

data "opnsense_ids_user_rule" "test" {
  id         = opnsense_ids_user_rule.test.id
  depends_on = [opnsense_ids_user_rule.test]
}
`, attrs)
}
