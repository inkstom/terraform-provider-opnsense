package ids

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/ids"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// userRuleDefinition is opnsense_ids_user_rule. The client's CRUD calls apply
// the change with ids/service/reconfigure.
var userRuleDefinition = generic.Definition[ids.UserRule, userRuleResourceModel]{
	ServiceName: "ids",
	TypeName:    "user_rule",

	ResourceSchema:   userRuleResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(userRuleResourceSchema(), "id"),

	FromModel: convertUserRuleSchemaToStruct,
	ToModel:   convertUserRuleStructToSchema,

	GetID: func(m *userRuleResourceModel) types.String { return m.Id },
	SetID: func(m *userRuleResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, r *ids.UserRule) (string, error) {
		return c.Ids().AddUserRule(ctx, r)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*ids.UserRule, error) {
		return c.Ids().GetUserRule(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, r *ids.UserRule) error {
		return c.Ids().UpdateUserRule(ctx, id, r)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Ids().DeleteUserRule(ctx, id)
	},
}
