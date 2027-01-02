package nginx

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// streamServerDefinition is opnsense_nginx_stream_server.
var streamServerDefinition = generic.Definition[nginx.StreamServer, streamServerResourceModel]{
	ServiceName: "nginx",
	TypeName:    "stream_server",

	ResourceSchema:   streamServerResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(streamServerResourceSchema(), "id"),

	FromModel: convertStreamServerSchemaToStruct,
	ToModel:   convertStreamServerStructToSchema,

	GetID: func(m *streamServerResourceModel) types.String { return m.Id },
	SetID: func(m *streamServerResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *nginx.StreamServer) (string, error) {
		return c.Nginx().AddStreamServer(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*nginx.StreamServer, error) {
		return c.Nginx().GetStreamServer(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *nginx.StreamServer) error {
		return c.Nginx().UpdateStreamServer(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Nginx().DeleteStreamServer(ctx, id)
	},
}
