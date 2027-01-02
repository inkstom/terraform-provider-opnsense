package haproxy

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsDefinition is opnsense_haproxy_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[haproxy.SettingsGeneral, settingsResourceModel]{
	ServiceName: "haproxy",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	MergeWriteOnly: keepInitAddrOrder,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*haproxy.SettingsGeneral, error) {
		result, err := c.Haproxy().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Haproxy.General, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *haproxy.SettingsGeneral) error {
		res, err := c.Haproxy().SettingsSet(ctx, &haproxy.Settings{General: *s})
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the HAProxy settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Haproxy().Client().ReconfigureService(ctx, "/haproxy/service/reconfigure")
	},
}
