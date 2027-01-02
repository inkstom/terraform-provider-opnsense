package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ospf6InterfaceDefinition is opnsense_quagga_ospf6_interface.
var ospf6InterfaceDefinition = generic.Definition[quagga.OSPF6Interface, ospf6InterfaceResourceModel]{
	ServiceName: "quagga",
	TypeName:    "ospf6_interface",

	ResourceSchema:   ospf6InterfaceResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ospf6InterfaceResourceSchema(), "id"),

	FromModel: convertOSPF6InterfaceSchemaToStruct,
	ToModel:   convertOSPF6InterfaceStructToSchema,

	GetID: func(m *ospf6InterfaceResourceModel) types.String { return m.Id },
	SetID: func(m *ospf6InterfaceResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.OSPF6Interface) (string, error) {
		return c.Quagga().AddOSPF6Interface(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.OSPF6Interface, error) {
		return c.Quagga().GetOSPF6Interface(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.OSPF6Interface) error {
		return c.Quagga().UpdateOSPF6Interface(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteOSPF6Interface(ctx, id)
	},
}
