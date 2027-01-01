package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ospfPrefixListDefinition is opnsense_quagga_ospf_prefixlist.
var ospfPrefixListDefinition = generic.Definition[quagga.OSPFPrefixList, ospfPrefixListResourceModel]{
	ServiceName: "quagga",
	TypeName:    "ospf_prefixlist",

	ResourceSchema:   ospfPrefixListResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ospfPrefixListResourceSchema(), "id"),

	FromModel: convertOSPFPrefixListSchemaToStruct,
	ToModel:   convertOSPFPrefixListStructToSchema,

	GetID: func(m *ospfPrefixListResourceModel) types.String { return m.Id },
	SetID: func(m *ospfPrefixListResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.OSPFPrefixList) (string, error) {
		return c.Quagga().AddOSPFPrefixList(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.OSPFPrefixList, error) {
		return c.Quagga().GetOSPFPrefixList(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.OSPFPrefixList) error {
		return c.Quagga().UpdateOSPFPrefixList(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteOSPFPrefixList(ctx, id)
	},
}
