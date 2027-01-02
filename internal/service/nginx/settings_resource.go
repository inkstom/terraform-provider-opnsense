package nginx

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsDefinition is opnsense_nginx_settings, a singleton: the generic package
// turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[nginx.Settings, settingsResourceModel]{
	ServiceName: "nginx",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*nginx.Settings, error) {
		result, err := c.Nginx().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Nginx, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *nginx.Settings) error {
		res, err := c.Nginx().SettingsSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the nginx settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Nginx().Client().ReconfigureService(ctx, "/nginx/service/reconfigure")
	},
}
