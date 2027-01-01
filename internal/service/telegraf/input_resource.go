package telegraf

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/telegraf"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// inputDefinition is opnsense_telegraf_input, a singleton: the generic package
// turns create into an import hint and delete into a state-only removal.
var inputDefinition = generic.Definition[telegraf.Input, inputResourceModel]{
	ServiceName: "telegraf",
	TypeName:    "input",

	ResourceSchema:   inputResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(inputResourceSchema()),

	FromModel: convertInputSchemaToStruct,
	ToModel:   convertInputStructToSchema,

	GetID: func(*inputResourceModel) types.String { return types.StringValue(inputID) },
	SetID: func(m *inputResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*telegraf.Input, error) {
		result, err := c.Telegraf().InputGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Input, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *telegraf.Input) error {
		res, err := c.Telegraf().InputSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the Telegraf input settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Telegraf().Client().ReconfigureService(ctx, "/telegraf/service/reconfigure")
	},
}
