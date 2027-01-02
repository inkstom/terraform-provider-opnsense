package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ospf6AreaDefinition is opnsense_quagga_ospf6_area.
var ospf6AreaDefinition = generic.Definition[quagga.OSPF6Area, ospf6AreaResourceModel]{
	ServiceName: "quagga",
	TypeName:    "ospf6_area",

	ResourceSchema:   ospf6AreaResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ospf6AreaResourceSchema(), "id"),

	FromModel: convertOSPF6AreaSchemaToStruct,
	ToModel:   convertOSPF6AreaStructToSchema,

	GetID: func(m *ospf6AreaResourceModel) types.String { return m.Id },
	SetID: func(m *ospf6AreaResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.OSPF6Area) (string, error) {
		return c.Quagga().AddOSPF6Area(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.OSPF6Area, error) {
		return c.Quagga().GetOSPF6Area(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.OSPF6Area) error {
		return c.Quagga().UpdateOSPF6Area(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteOSPF6Area(ctx, id)
	},
}
