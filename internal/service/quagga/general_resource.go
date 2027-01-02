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

// generalDefinition is opnsense_quagga_settings, a singleton.
var generalDefinition = generic.Definition[quagga.QuaggaGeneral, generalResourceModel]{
	ServiceName: "quagga",
	TypeName:    "settings",

	ResourceSchema:   generalResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(generalResourceSchema()),

	FromModel: convertGeneralSchemaToStruct,
	ToModel:   convertGeneralStructToSchema,

	GetID: func(*generalResourceModel) types.String { return types.StringValue(generalID) },
	SetID: func(m *generalResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*quagga.QuaggaGeneral, error) {
		result, err := c.Quagga().GeneralGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.General, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *quagga.QuaggaGeneral) error {
		res, err := c.Quagga().GeneralSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the FRR general settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Quagga().Client().ReconfigureService(ctx, "/quagga/service/reconfigure")
	},
}
