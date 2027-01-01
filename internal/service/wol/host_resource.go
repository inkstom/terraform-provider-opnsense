package wol

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/wol"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// hostDefinition is opnsense_wol_host. Wake-on-LAN has no service, so
// nothing is reconfigured.
var hostDefinition = generic.Definition[wol.Host, hostResourceModel]{
	ServiceName: "wol",
	TypeName:    "host",

	ResourceSchema:   hostResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(hostResourceSchema(), "id"),

	FromModel: convertHostSchemaToStruct,
	ToModel:   convertHostStructToSchema,

	GetID: func(m *hostResourceModel) types.String { return m.Id },
	SetID: func(m *hostResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, h *wol.Host) (string, error) {
		return c.Wol().AddHost(ctx, h)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*wol.Host, error) {
		return c.Wol().GetHost(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, h *wol.Host) error {
		return c.Wol().UpdateHost(ctx, id, h)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Wol().DeleteHost(ctx, id)
	},
}
