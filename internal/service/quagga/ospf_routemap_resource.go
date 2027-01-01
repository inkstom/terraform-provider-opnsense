package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ospfRouteMapDefinition is opnsense_quagga_ospf_routemap.
var ospfRouteMapDefinition = generic.Definition[quagga.OSPFRouteMap, ospfRouteMapResourceModel]{
	ServiceName: "quagga",
	TypeName:    "ospf_routemap",

	ResourceSchema:   ospfRouteMapResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ospfRouteMapResourceSchema(), "id"),

	FromModel: convertOSPFRouteMapSchemaToStruct,
	ToModel:   convertOSPFRouteMapStructToSchema,

	GetID: func(m *ospfRouteMapResourceModel) types.String { return m.Id },
	SetID: func(m *ospfRouteMapResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.OSPFRouteMap) (string, error) {
		return c.Quagga().AddOSPFRouteMap(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.OSPFRouteMap, error) {
		return c.Quagga().GetOSPFRouteMap(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.OSPFRouteMap) error {
		return c.Quagga().UpdateOSPFRouteMap(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteOSPFRouteMap(ctx, id)
	},
}
