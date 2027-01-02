package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ospfRedistributionDefinition is opnsense_quagga_ospf_redistribution.
var ospfRedistributionDefinition = generic.Definition[quagga.OSPFRedistribution, ospfRedistributionResourceModel]{
	ServiceName: "quagga",
	TypeName:    "ospf_redistribution",

	ResourceSchema:   ospfRedistributionResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ospfRedistributionResourceSchema(), "id"),

	FromModel: convertOSPFRedistributionSchemaToStruct,
	ToModel:   convertOSPFRedistributionStructToSchema,

	GetID: func(m *ospfRedistributionResourceModel) types.String { return m.Id },
	SetID: func(m *ospfRedistributionResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.OSPFRedistribution) (string, error) {
		return c.Quagga().AddOSPFRedistribution(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.OSPFRedistribution, error) {
		return c.Quagga().GetOSPFRedistribution(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.OSPFRedistribution) error {
		return c.Quagga().UpdateOSPFRedistribution(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteOSPFRedistribution(ctx, id)
	},
}
