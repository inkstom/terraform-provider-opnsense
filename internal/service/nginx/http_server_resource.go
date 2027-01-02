package nginx

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// httpServerDefinition is opnsense_nginx_http_server.
var httpServerDefinition = generic.Definition[nginx.HttpServer, httpServerResourceModel]{
	ServiceName: "nginx",
	TypeName:    "http_server",

	ResourceSchema:   httpServerResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(httpServerResourceSchema(), "id"),

	FromModel: convertHttpServerSchemaToStruct,
	ToModel:   convertHttpServerStructToSchema,

	GetID: func(m *httpServerResourceModel) types.String { return m.Id },
	SetID: func(m *httpServerResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *nginx.HttpServer) (string, error) {
		return c.Nginx().AddHttpServer(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*nginx.HttpServer, error) {
		return c.Nginx().GetHttpServer(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *nginx.HttpServer) error {
		return c.Nginx().UpdateHttpServer(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Nginx().DeleteHttpServer(ctx, id)
	},
}
