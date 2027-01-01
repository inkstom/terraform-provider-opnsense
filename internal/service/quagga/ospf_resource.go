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

// ospfDefinition is opnsense_quagga_ospf, a singleton: the generic package
// turns create into an import hint and delete into a state-only removal.
var ospfDefinition = generic.Definition[quagga.QuaggaOSPF, ospfResourceModel]{
	ServiceName: "quagga",
	TypeName:    "ospf",

	ResourceSchema:   ospfResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ospfResourceSchema()),

	FromModel: convertOSPFSchemaToStruct,
	ToModel:   convertOSPFStructToSchema,

	GetID: func(*ospfResourceModel) types.String { return types.StringValue(ospfID) },
	SetID: func(m *ospfResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*quagga.QuaggaOSPF, error) {
		result, err := c.Quagga().OSPFGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.OSPF, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *quagga.QuaggaOSPF) error {
		// os-frr 1.x keeps passive interfaces here (2.x moved them to the
		// interface); send back what the box has so an update doesn't clear them.
		cur, err := c.Quagga().OSPFGet(ctx)
		if err != nil {
			return err
		}
		s.PassiveInterfaces = cur.OSPF.PassiveInterfaces
		res, err := c.Quagga().OSPFSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the OSPF settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Quagga().Client().ReconfigureService(ctx, "/quagga/service/reconfigure")
	},
}
