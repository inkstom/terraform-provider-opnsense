package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ospf6PrefixListDefinition is opnsense_quagga_ospf6_prefixlist.
var ospf6PrefixListDefinition = generic.Definition[quagga.OSPF6PrefixList, ospf6PrefixListResourceModel]{
	ServiceName: "quagga",
	TypeName:    "ospf6_prefixlist",

	ResourceSchema:   ospf6PrefixListResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ospf6PrefixListResourceSchema(), "id"),

	FromModel: convertOSPF6PrefixListSchemaToStruct,
	ToModel:   convertOSPF6PrefixListStructToSchema,

	GetID: func(m *ospf6PrefixListResourceModel) types.String { return m.Id },
	SetID: func(m *ospf6PrefixListResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.OSPF6PrefixList) (string, error) {
		return c.Quagga().AddOSPF6PrefixList(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.OSPF6PrefixList, error) {
		return c.Quagga().GetOSPF6PrefixList(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.OSPF6PrefixList) error {
		return c.Quagga().UpdateOSPF6PrefixList(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteOSPF6PrefixList(ctx, id)
	},
}
