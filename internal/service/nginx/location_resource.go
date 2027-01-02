package nginx

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// locationDefinition is opnsense_nginx_location.
var locationDefinition = generic.Definition[nginx.Location, locationResourceModel]{
	ServiceName: "nginx",
	TypeName:    "location",

	ResourceSchema:   locationResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(locationResourceSchema(), "id"),

	FromModel: convertLocationSchemaToStruct,
	ToModel:   convertLocationStructToSchema,

	GetID: func(m *locationResourceModel) types.String { return m.Id },
	SetID: func(m *locationResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *nginx.Location) (string, error) {
		return c.Nginx().AddLocation(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*nginx.Location, error) {
		return c.Nginx().GetLocation(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *nginx.Location) error {
		return c.Nginx().UpdateLocation(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Nginx().DeleteLocation(ctx, id)
	},
}
