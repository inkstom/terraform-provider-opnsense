package nut

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/nut"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsDefinition is opnsense_nut_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[nut.Settings, settingsResourceModel]{
	ServiceName: "nut",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*nut.Settings, error) {
		result, err := c.Nut().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Nut, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *nut.Settings) error {
		res, err := c.Nut().SettingsSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the NUT settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Nut().Client().ReconfigureService(ctx, "/nut/service/reconfigure")
	},
}
