package core

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/inkstom/opnsense-go/pkg/core"
	"github.com/inkstom/opnsense-go/pkg/opnsense"
	"github.com/inkstom/terraform-provider-opnsense/internal/provider/generic"
	"github.com/inkstom/terraform-provider-opnsense/internal/tools"
)

// firmwareSettingsDefinition is opnsense_firmware_settings, a singleton. It
// has no Reconfigure: firmware/set reloads the repository settings itself.
var firmwareSettingsDefinition = generic.Definition[core.FirmwareSettings, firmwareSettingsResourceModel]{
	ServiceName: "firmware",
	TypeName:    "settings",

	ResourceSchema:   firmwareSettingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(firmwareSettingsResourceSchema()),

	FromModel: func(m *firmwareSettingsResourceModel) (*core.FirmwareSettings, error) {
		return convertFirmwareSettingsSchemaToStruct(m), nil
	},
	ToModel: func(s *core.FirmwareSettings) (*firmwareSettingsResourceModel, error) {
		return convertFirmwareSettingsStructToSchema(s), nil
	},

	GetID: func(*firmwareSettingsResourceModel) types.String { return types.StringValue(firmwareSettingsID) },
	SetID: func(m *firmwareSettingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*core.FirmwareSettings, error) {
		result, err := c.Core().FirmwareGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Firmware, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *core.FirmwareSettings) error {
		res, err := c.Core().FirmwareSet(ctx, s)
		if err != nil {
			return err
		}
		// firmware/set answers "ok", or "failure" with the validation messages.
		if res.Status != "ok" {
			return fmt.Errorf("firmware settings not saved: %v", res.StatusMsg)
		}
		return nil
	},
}
