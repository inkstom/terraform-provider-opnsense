package proxy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/inkstom/opnsense-go/pkg/opnsense"
	"github.com/inkstom/opnsense-go/pkg/proxy"
	"github.com/inkstom/terraform-provider-opnsense/internal/provider/generic"
	"github.com/inkstom/terraform-provider-opnsense/internal/tools"
)

// pacRuleDefinition is opnsense_web_proxy_pac_rule.
var pacRuleDefinition = generic.Definition[proxy.PacRule, pacRuleResourceModel]{
	ServiceName: "web_proxy",
	TypeName:    "pac_rule",

	ResourceSchema:   pacRuleResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(pacRuleResourceSchema(), "id"),

	FromModel: convertPacRuleSchemaToStruct,
	ToModel:   convertPacRuleStructToSchema,

	GetID: func(m *pacRuleResourceModel) types.String { return m.Id },
	SetID: func(m *pacRuleResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *proxy.PacRule) (string, error) {
		return c.Proxy().AddPacRule(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*proxy.PacRule, error) {
		return c.Proxy().GetPacRule(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *proxy.PacRule) error {
		return c.Proxy().UpdatePacRule(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Proxy().DeletePacRule(ctx, id)
	},
}
