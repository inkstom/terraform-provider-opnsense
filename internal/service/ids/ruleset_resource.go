package ids

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/inkstom/opnsense-go/pkg/ids"
	"github.com/inkstom/opnsense-go/pkg/opnsense"
	"github.com/inkstom/terraform-provider-opnsense/internal/provider/generic"
	"github.com/inkstom/terraform-provider-opnsense/internal/tools"
)

// rulesetDefinition is opnsense_ids_ruleset. Rulesets are keyed by file name and
// always exist, so create and update set the enabled flag and delete clears it.
// SetRuleset applies the change with ids/service/reconfigure.
var rulesetDefinition = generic.Definition[ids.Ruleset, rulesetResourceModel]{
	ServiceName: "ids",
	TypeName:    "ruleset",

	ResourceSchema:   rulesetResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(rulesetResourceSchema(), "id"),

	FromModel: convertRulesetSchemaToStruct,
	ToModel:   convertRulesetStructToSchema,

	GetID: func(m *rulesetResourceModel) types.String { return m.Id },
	SetID: func(m *rulesetResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, r *ids.Ruleset) (string, error) {
		// No ID on error: an unknown file name must not land in state.
		if err := c.Ids().SetRuleset(ctx, r.Filename, r.Enabled == "1"); err != nil {
			return "", err
		}
		return r.Filename, nil
	},
	Read: func(ctx context.Context, c opnsense.Client, filename string) (*ids.Ruleset, error) {
		return c.Ids().GetRuleset(ctx, filename)
	},
	Update: func(ctx context.Context, c opnsense.Client, filename string, r *ids.Ruleset) error {
		return c.Ids().SetRuleset(ctx, filename, r.Enabled == "1")
	},
	Delete: func(ctx context.Context, c opnsense.Client, filename string) error {
		return c.Ids().SetRuleset(ctx, filename, false)
	},
}
