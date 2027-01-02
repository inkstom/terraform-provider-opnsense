package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ospf6RedistributionDefinition is opnsense_quagga_ospf6_redistribution.
var ospf6RedistributionDefinition = generic.Definition[quagga.OSPF6Redistribution, ospf6RedistributionResourceModel]{
	ServiceName: "quagga",
	TypeName:    "ospf6_redistribution",

	ResourceSchema:   ospf6RedistributionResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ospf6RedistributionResourceSchema(), "id"),

	FromModel: convertOSPF6RedistributionSchemaToStruct,
	ToModel:   convertOSPF6RedistributionStructToSchema,

	GetID: func(m *ospf6RedistributionResourceModel) types.String { return m.Id },
	SetID: func(m *ospf6RedistributionResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.OSPF6Redistribution) (string, error) {
		return c.Quagga().AddOSPF6Redistribution(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.OSPF6Redistribution, error) {
		return c.Quagga().GetOSPF6Redistribution(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.OSPF6Redistribution) error {
		return c.Quagga().UpdateOSPF6Redistribution(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteOSPF6Redistribution(ctx, id)
	},
}
