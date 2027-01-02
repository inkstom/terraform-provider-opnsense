package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ospf6RouteMapDefinition is opnsense_quagga_ospf6_routemap.
var ospf6RouteMapDefinition = generic.Definition[quagga.OSPF6RouteMap, ospf6RouteMapResourceModel]{
	ServiceName: "quagga",
	TypeName:    "ospf6_routemap",

	ResourceSchema:   ospf6RouteMapResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ospf6RouteMapResourceSchema(), "id"),

	FromModel: convertOSPF6RouteMapSchemaToStruct,
	ToModel:   convertOSPF6RouteMapStructToSchema,

	GetID: func(m *ospf6RouteMapResourceModel) types.String { return m.Id },
	SetID: func(m *ospf6RouteMapResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.OSPF6RouteMap) (string, error) {
		return c.Quagga().AddOSPF6RouteMap(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.OSPF6RouteMap, error) {
		return c.Quagga().GetOSPF6RouteMap(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.OSPF6RouteMap) error {
		return c.Quagga().UpdateOSPF6RouteMap(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteOSPF6RouteMap(ctx, id)
	},
}
