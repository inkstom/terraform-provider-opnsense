package nginx

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// upstreamServerDefinition is opnsense_nginx_upstream_server.
var upstreamServerDefinition = generic.Definition[nginx.UpstreamServer, upstreamServerResourceModel]{
	ServiceName: "nginx",
	TypeName:    "upstream_server",

	ResourceSchema:   upstreamServerResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(upstreamServerResourceSchema(), "id"),

	FromModel: convertUpstreamServerSchemaToStruct,
	ToModel:   convertUpstreamServerStructToSchema,

	GetID: func(m *upstreamServerResourceModel) types.String { return m.Id },
	SetID: func(m *upstreamServerResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *nginx.UpstreamServer) (string, error) {
		return c.Nginx().AddUpstreamServer(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*nginx.UpstreamServer, error) {
		return c.Nginx().GetUpstreamServer(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *nginx.UpstreamServer) error {
		return c.Nginx().UpdateUpstreamServer(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Nginx().DeleteUpstreamServer(ctx, id)
	},
}
