package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ospfNetworkDefinition is opnsense_quagga_ospf_network.
var ospfNetworkDefinition = generic.Definition[quagga.OSPFNetwork, ospfNetworkResourceModel]{
	ServiceName: "quagga",
	TypeName:    "ospf_network",

	ResourceSchema:   ospfNetworkResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ospfNetworkResourceSchema(), "id"),

	FromModel: convertOSPFNetworkSchemaToStruct,
	ToModel:   convertOSPFNetworkStructToSchema,

	GetID: func(m *ospfNetworkResourceModel) types.String { return m.Id },
	SetID: func(m *ospfNetworkResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.OSPFNetwork) (string, error) {
		return c.Quagga().AddOSPFNetwork(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.OSPFNetwork, error) {
		return c.Quagga().GetOSPFNetwork(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.OSPFNetwork) error {
		return c.Quagga().UpdateOSPFNetwork(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteOSPFNetwork(ctx, id)
	},
}
