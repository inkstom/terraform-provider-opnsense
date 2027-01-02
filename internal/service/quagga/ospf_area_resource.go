package quagga

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/inkstom/opnsense-go/pkg/opnsense"
	"github.com/inkstom/opnsense-go/pkg/quagga"
	"github.com/inkstom/terraform-provider-opnsense/internal/provider/generic"
	"github.com/inkstom/terraform-provider-opnsense/internal/tools"
)

// ospfAreaDefinition is opnsense_quagga_ospf_area.
var ospfAreaDefinition = generic.Definition[quagga.OSPFArea, ospfAreaResourceModel]{
	ServiceName: "quagga",
	TypeName:    "ospf_area",

	ResourceSchema:   ospfAreaResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ospfAreaResourceSchema(), "id"),

	FromModel: convertOSPFAreaSchemaToStruct,
	ToModel:   convertOSPFAreaStructToSchema,

	GetID: func(m *ospfAreaResourceModel) types.String { return m.Id },
	SetID: func(m *ospfAreaResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.OSPFArea) (string, error) {
		return c.Quagga().AddOSPFArea(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.OSPFArea, error) {
		return c.Quagga().GetOSPFArea(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.OSPFArea) error {
		return c.Quagga().UpdateOSPFArea(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteOSPFArea(ctx, id)
	},
}
