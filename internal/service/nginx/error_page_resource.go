package nginx

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// errorPageDefinition is opnsense_nginx_error_page.
var errorPageDefinition = generic.Definition[nginx.Errorpage, errorPageResourceModel]{
	ServiceName: "nginx",
	TypeName:    "error_page",

	ResourceSchema:   errorPageResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(errorPageResourceSchema(), "id"),

	FromModel: convertErrorPageSchemaToStruct,
	ToModel:   convertErrorPageStructToSchema,

	GetID: func(m *errorPageResourceModel) types.String { return m.Id },
	SetID: func(m *errorPageResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *nginx.Errorpage) (string, error) {
		return c.Nginx().AddErrorpage(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*nginx.Errorpage, error) {
		return c.Nginx().GetErrorpage(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *nginx.Errorpage) error {
		return c.Nginx().UpdateErrorpage(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Nginx().DeleteErrorpage(ctx, id)
	},
}
