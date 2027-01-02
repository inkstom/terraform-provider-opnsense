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

// outputDefinition is opnsense_telegraf_output, a singleton: the generic package
// turns create into an import hint and delete into a state-only removal.
var outputDefinition = generic.Definition[telegraf.Output, outputResourceModel]{
	ServiceName: "telegraf",
	TypeName:    "output",

	ResourceSchema:   outputResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(outputResourceSchema()),

	FromModel: convertOutputSchemaToStruct,
	ToModel:   convertOutputStructToSchema,

	GetID: func(*outputResourceModel) types.String { return types.StringValue(outputID) },
	SetID: func(m *outputResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*telegraf.Output, error) {
		result, err := c.Telegraf().OutputGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Output, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *telegraf.Output) error {
		res, err := c.Telegraf().OutputSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the Telegraf output settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Telegraf().Client().ReconfigureService(ctx, "/telegraf/service/reconfigure")
	},
}
