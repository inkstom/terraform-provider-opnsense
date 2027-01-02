package proxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/proxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// pacMatchDefinition is opnsense_web_proxy_pac_match.
var pacMatchDefinition = generic.Definition[proxy.PacMatch, pacMatchResourceModel]{
	ServiceName: "web_proxy",
	TypeName:    "pac_match",

	ResourceSchema:   pacMatchResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(pacMatchResourceSchema(), "id"),

	FromModel: convertPacMatchSchemaToStruct,
	ToModel:   convertPacMatchStructToSchema,

	GetID: func(m *pacMatchResourceModel) types.String { return m.Id },
	SetID: func(m *pacMatchResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *proxy.PacMatch) (string, error) {
		return c.Proxy().AddPacMatch(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*proxy.PacMatch, error) {
		return c.Proxy().GetPacMatch(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *proxy.PacMatch) error {
		return c.Proxy().UpdatePacMatch(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Proxy().DeletePacMatch(ctx, id)
	},
}
