package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ospfNeighborDefinition is opnsense_quagga_ospf_neighbor.
var ospfNeighborDefinition = generic.Definition[quagga.OSPFNeighbor, ospfNeighborResourceModel]{
	ServiceName: "quagga",
	TypeName:    "ospf_neighbor",

	ResourceSchema:   ospfNeighborResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ospfNeighborResourceSchema(), "id"),

	FromModel: convertOSPFNeighborSchemaToStruct,
	ToModel:   convertOSPFNeighborStructToSchema,

	GetID: func(m *ospfNeighborResourceModel) types.String { return m.Id },
	SetID: func(m *ospfNeighborResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.OSPFNeighbor) (string, error) {
		return c.Quagga().AddOSPFNeighbor(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.OSPFNeighbor, error) {
		return c.Quagga().GetOSPFNeighbor(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.OSPFNeighbor) error {
		return c.Quagga().UpdateOSPFNeighbor(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteOSPFNeighbor(ctx, id)
	},
}
