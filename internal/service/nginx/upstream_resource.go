package nginx

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// upstreamDefinition is opnsense_nginx_upstream.
var upstreamDefinition = generic.Definition[nginx.Upstream, upstreamResourceModel]{
	ServiceName: "nginx",
	TypeName:    "upstream",

	ResourceSchema:   upstreamResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(upstreamResourceSchema(), "id"),

	FromModel: convertUpstreamSchemaToStruct,
	ToModel:   convertUpstreamStructToSchema,

	GetID: func(m *upstreamResourceModel) types.String { return m.Id },
	SetID: func(m *upstreamResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *nginx.Upstream) (string, error) {
		return c.Nginx().AddUpstream(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*nginx.Upstream, error) {
		return c.Nginx().GetUpstream(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *nginx.Upstream) error {
		return c.Nginx().UpdateUpstream(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Nginx().DeleteUpstream(ctx, id)
	},
}
