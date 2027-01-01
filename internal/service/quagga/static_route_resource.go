package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// staticRouteDefinition is opnsense_quagga_static_route.
var staticRouteDefinition = generic.Definition[quagga.StaticRoute, staticRouteResourceModel]{
	ServiceName: "quagga",
	TypeName:    "static_route",

	ResourceSchema:   staticRouteResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(staticRouteResourceSchema(), "id"),

	FromModel: convertStaticRouteSchemaToStruct,
	ToModel:   convertStaticRouteStructToSchema,

	GetID: func(m *staticRouteResourceModel) types.String { return m.Id },
	SetID: func(m *staticRouteResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.StaticRoute) (string, error) {
		return c.Quagga().AddStaticRoute(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.StaticRoute, error) {
		return c.Quagga().GetStaticRoute(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.StaticRoute) error {
		return c.Quagga().UpdateStaticRoute(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteStaticRoute(ctx, id)
	},
}
