package postfix

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/postfix"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// antispamDefinition is opnsense_postfix_antispam, a singleton: the generic package
// turns create into an import hint and delete into a state-only removal.
var antispamDefinition = generic.Definition[postfix.Antispam, antispamResourceModel]{
	ServiceName: "postfix",
	TypeName:    "antispam",

	ResourceSchema:   antispamResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(antispamResourceSchema()),

	FromModel: convertAntispamSchemaToStruct,
	ToModel:   convertAntispamStructToSchema,

	GetID: func(*antispamResourceModel) types.String { return types.StringValue(antispamID) },
	SetID: func(m *antispamResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*postfix.Antispam, error) {
		result, err := c.Postfix().AntispamGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Antispam, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *postfix.Antispam) error {
		res, err := c.Postfix().AntispamSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the Postfix antispam settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Postfix().Client().ReconfigureService(ctx, "/postfix/service/reconfigure")
	},
}
