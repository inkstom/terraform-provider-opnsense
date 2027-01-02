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

// settingsDefinition is opnsense_postfix_settings, a singleton: the generic package
// turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[postfix.General, settingsResourceModel]{
	ServiceName: "postfix",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*postfix.General, error) {
		result, err := c.Postfix().GeneralGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.General, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *postfix.General) error {
		res, err := c.Postfix().GeneralSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the Postfix general settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Postfix().Client().ReconfigureService(ctx, "/postfix/service/reconfigure")
	},
}
