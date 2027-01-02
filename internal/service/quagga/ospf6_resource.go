package quagga

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ospf6Definition is opnsense_quagga_ospf6, a singleton: the generic package
// turns create into an import hint and delete into a state-only removal.
var ospf6Definition = generic.Definition[quagga.QuaggaOSPF6, ospf6ResourceModel]{
	ServiceName: "quagga",
	TypeName:    "ospf6",

	ResourceSchema:   ospf6ResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ospf6ResourceSchema()),

	FromModel: convertOSPF6SchemaToStruct,
	ToModel:   convertOSPF6StructToSchema,

	GetID: func(*ospf6ResourceModel) types.String { return types.StringValue(ospf6ID) },
	SetID: func(m *ospf6ResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*quagga.QuaggaOSPF6, error) {
		result, err := c.Quagga().OSPF6Get(ctx)
		if err != nil {
			return nil, err
		}
		return &result.OSPF6, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *quagga.QuaggaOSPF6) error {
		res, err := c.Quagga().OSPF6Set(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the OSPFv3 settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Quagga().Client().ReconfigureService(ctx, "/quagga/service/reconfigure")
	},
}
