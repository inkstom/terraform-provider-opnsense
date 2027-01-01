package ids

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/ids"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ruleAdjustmentDefinition is opnsense_ids_rule_adjustment, the API's
// PolicyRule. The client's CRUD calls apply the change with ids/service/reconfigure.
var ruleAdjustmentDefinition = generic.Definition[ids.PolicyRule, ruleAdjustmentResourceModel]{
	ServiceName: "ids",
	TypeName:    "rule_adjustment",

	ResourceSchema:   ruleAdjustmentResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ruleAdjustmentResourceSchema(), "id"),

	FromModel: convertRuleAdjustmentSchemaToStruct,
	ToModel:   convertRuleAdjustmentStructToSchema,

	GetID: func(m *ruleAdjustmentResourceModel) types.String { return m.Id },
	SetID: func(m *ruleAdjustmentResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, r *ids.PolicyRule) (string, error) {
		return c.Ids().AddPolicyRule(ctx, r)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*ids.PolicyRule, error) {
		return c.Ids().GetPolicyRule(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, r *ids.PolicyRule) error {
		return c.Ids().UpdatePolicyRule(ctx, id, r)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Ids().DeletePolicyRule(ctx, id)
	},
}
