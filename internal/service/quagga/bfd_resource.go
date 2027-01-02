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

const bfdID = "quagga_bfd"

// frrDaemonRestartNote goes in every daemon settings description: os-frr's
// service/reconfigure only reloads the configuration of running daemons, and
// its stop only stops the daemons still enabled.
const frrDaemonRestartNote = "os-frr applies changes with a reload, which neither starts nor stops a daemon. Enabling it while FRR already runs takes effect at the next FRR restart (for example after switching `opnsense_quagga_settings` off and on). Disabling it while FRR runs leaves the daemon process running even after FRR stops, so switch `opnsense_quagga_settings` off first (`depends_on` on it)."

type bfdResourceModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	Id      types.String `tfsdk:"id"`
}

func bfdResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "FRR BFD settings (Routing > BFD > General). Requires the `os-frr` plugin, and `opnsense_quagga_settings` must be enabled for BFD to run. " +
			frrDaemonRestartNote + " " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + bfdID + "\"`); " +
			"destroying it only removes it from state and leaves BFD as it is.",
		Attributes: map[string]schema.Attribute{
			"enabled": tools.KeepBool("This will activate the BFD service. OPNsense defaults to `false`."),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + bfdID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// bfdDefinition is opnsense_quagga_bfd, a singleton.
var bfdDefinition = generic.Definition[quagga.QuaggaBFD, bfdResourceModel]{
	ServiceName: "quagga",
	TypeName:    "bfd",

	ResourceSchema:   bfdResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(bfdResourceSchema()),

	FromModel: func(m *bfdResourceModel) (*quagga.QuaggaBFD, error) {
		return &quagga.QuaggaBFD{Enabled: tools.BoolToString(m.Enabled.ValueBool())}, nil
	},
	ToModel: func(s *quagga.QuaggaBFD) (*bfdResourceModel, error) {
		return &bfdResourceModel{Enabled: types.BoolValue(tools.StringToBool(s.Enabled)), Id: types.StringValue(bfdID)}, nil
	},

	GetID: func(*bfdResourceModel) types.String { return types.StringValue(bfdID) },
	SetID: func(m *bfdResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*quagga.QuaggaBFD, error) {
		result, err := c.Quagga().BFDGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.BFD, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *quagga.QuaggaBFD) error {
		res, err := c.Quagga().BFDSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the BFD settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Quagga().Client().ReconfigureService(ctx, "/quagga/service/reconfigure")
	},
}
