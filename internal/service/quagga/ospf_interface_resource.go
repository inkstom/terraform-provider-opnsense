package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ospfInterfaceDefinition is opnsense_quagga_ospf_interface.
var ospfInterfaceDefinition = generic.Definition[quagga.OSPFInterface, ospfInterfaceResourceModel]{
	ServiceName: "quagga",
	TypeName:    "ospf_interface",

	ResourceSchema:   ospfInterfaceResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ospfInterfaceResourceSchema(), "id"),

	FromModel: convertOSPFInterfaceSchemaToStruct,
	ToModel:   convertOSPFInterfaceStructToSchema,

	GetID: func(m *ospfInterfaceResourceModel) types.String { return m.Id },
	SetID: func(m *ospfInterfaceResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.OSPFInterface) (string, error) {
		return c.Quagga().AddOSPFInterface(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.OSPFInterface, error) {
		return c.Quagga().GetOSPFInterface(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.OSPFInterface) error {
		return c.Quagga().UpdateOSPFInterface(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteOSPFInterface(ctx, id)
	},
}
