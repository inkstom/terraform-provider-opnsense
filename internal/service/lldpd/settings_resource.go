package lldpd

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/lldpd"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// settingsDefinition is opnsense_lldpd_settings, a singleton: the generic package
// turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[lldpd.General, settingsResourceModel]{
	ServiceName: "lldpd",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: convertSettingsSchemaToStruct,
	ToModel:   convertSettingsStructToSchema,

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*lldpd.General, error) {
		result, err := c.Lldpd().GeneralGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.General, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *lldpd.General) error {
		res, err := c.Lldpd().GeneralSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the LLDPd general settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Lldpd().Client().ReconfigureService(ctx, "/lldpd/service/reconfigure")
	},
}
