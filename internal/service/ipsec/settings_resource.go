package ipsec

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/inkstom/opnsense-go/pkg/ipsec"
	"github.com/inkstom/opnsense-go/pkg/opnsense"
	"github.com/inkstom/terraform-provider-opnsense/internal/provider/generic"
)

// settingsDefinition is opnsense_ipsec_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[ipsec.SettingsBody, settingsResourceModel]{
	ServiceName: "ipsec",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: settingsDataSourceSchema(),

	FromModel: func(m *settingsResourceModel) (*ipsec.SettingsBody, error) {
		return convertSettingsSchemaToStruct(m), nil
	},
	ToModel: func(s *ipsec.SettingsBody) (*settingsResourceModel, error) {
		return convertSettingsStructToSchema(s), nil
	},

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*ipsec.SettingsBody, error) {
		result, err := c.Ipsec().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Ipsec, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *ipsec.SettingsBody) error {
		res, err := c.Ipsec().SettingsSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the IPsec settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Ipsec().Client().ReconfigureService(ctx, "/ipsec/service/reconfigure")
	},
}
