package nginx

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/inkstom/opnsense-go/pkg/nginx"
	"github.com/inkstom/opnsense-go/pkg/opnsense"
	"github.com/inkstom/terraform-provider-opnsense/internal/provider/generic"
	"github.com/inkstom/terraform-provider-opnsense/internal/tools"
)

// limitZoneDefinition is opnsense_nginx_limit_zone.
var limitZoneDefinition = generic.Definition[nginx.LimitZone, limitZoneResourceModel]{
	ServiceName: "nginx",
	TypeName:    "limit_zone",

	ResourceSchema:   limitZoneResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(limitZoneResourceSchema(), "id"),

	FromModel: convertLimitZoneSchemaToStruct,
	ToModel:   convertLimitZoneStructToSchema,

	GetID: func(m *limitZoneResourceModel) types.String { return m.Id },
	SetID: func(m *limitZoneResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *nginx.LimitZone) (string, error) {
		return c.Nginx().AddLimitZone(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*nginx.LimitZone, error) {
		return c.Nginx().GetLimitZone(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *nginx.LimitZone) error {
		return c.Nginx().UpdateLimitZone(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Nginx().DeleteLimitZone(ctx, id)
	},
}
