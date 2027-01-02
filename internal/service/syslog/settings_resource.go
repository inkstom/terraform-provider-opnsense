package syslog

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/inkstom/opnsense-go/pkg/opnsense"
	"github.com/inkstom/opnsense-go/pkg/syslog"
	"github.com/inkstom/terraform-provider-opnsense/internal/provider/generic"
)

// settingsDefinition is opnsense_syslog_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[syslog.GeneralSettings, settingsResourceModel]{
	ServiceName: "syslog",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: settingsDataSourceSchema(),

	FromModel: func(m *settingsResourceModel) (*syslog.GeneralSettings, error) {
		return &convertSettingsSchemaToStruct(m).General, nil
	},
	ToModel: func(s *syslog.GeneralSettings) (*settingsResourceModel, error) {
		return convertSettingsStructToSchema(s), nil
	},

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*syslog.GeneralSettings, error) {
		result, err := c.Syslog().GeneralGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Syslog.General, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *syslog.GeneralSettings) error {
		res, err := c.Syslog().GeneralSet(ctx, &syslog.GeneralSettingsBody{General: *s})
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("syslog settings not saved: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		_, err := c.Syslog().GeneralReconfigure(ctx)
		return err
	},
}
