package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// bfdNeighborDefinition is opnsense_quagga_bfd_neighbor.
var bfdNeighborDefinition = generic.Definition[quagga.BFDNeighbor, bfdNeighborResourceModel]{
	ServiceName: "quagga",
	TypeName:    "bfd_neighbor",

	ResourceSchema:   bfdNeighborResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(bfdNeighborResourceSchema(), "id"),

	FromModel: convertBFDNeighborSchemaToStruct,
	ToModel:   convertBFDNeighborStructToSchema,

	GetID: func(m *bfdNeighborResourceModel) types.String { return m.Id },
	SetID: func(m *bfdNeighborResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.BFDNeighbor) (string, error) {
		return c.Quagga().AddBFDNeighbor(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.BFDNeighbor, error) {
		return c.Quagga().GetBFDNeighbor(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.BFDNeighbor) error {
		return c.Quagga().UpdateBFDNeighbor(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteBFDNeighbor(ctx, id)
	},
}
