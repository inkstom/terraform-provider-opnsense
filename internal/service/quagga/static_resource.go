package quagga

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const staticID = "quagga_static"

type staticResourceModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	Id      types.String `tfsdk:"id"`
}

func staticResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "FRR staticd settings (Routing > Static). Requires the `os-frr` plugin, and `opnsense_quagga_settings` must be enabled for staticd to run. " +
			frrDaemonRestartNote + " " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + staticID + "\"`); " +
			"destroying it only removes it from state and leaves staticd as it is.",
		Attributes: map[string]schema.Attribute{
			"enabled": tools.KeepBool("This will activate the staticd service. OPNsense defaults to `false`."),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + staticID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// staticDefinition is opnsense_quagga_static, a singleton.
var staticDefinition = generic.Definition[quagga.QuaggaStatic, staticResourceModel]{
	ServiceName: "quagga",
	TypeName:    "static",

	ResourceSchema:   staticResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(staticResourceSchema()),

	FromModel: func(m *staticResourceModel) (*quagga.QuaggaStatic, error) {
		return &quagga.QuaggaStatic{Enabled: tools.BoolToString(m.Enabled.ValueBool())}, nil
	},
	ToModel: func(s *quagga.QuaggaStatic) (*staticResourceModel, error) {
		return &staticResourceModel{Enabled: types.BoolValue(tools.StringToBool(s.Enabled)), Id: types.StringValue(staticID)}, nil
	},

	GetID: func(*staticResourceModel) types.String { return types.StringValue(staticID) },
	SetID: func(m *staticResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*quagga.QuaggaStatic, error) {
		result, err := c.Quagga().StaticGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Static, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *quagga.QuaggaStatic) error {
		res, err := c.Quagga().StaticSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the staticd settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Quagga().Client().ReconfigureService(ctx, "/quagga/service/reconfigure")
	},
}
