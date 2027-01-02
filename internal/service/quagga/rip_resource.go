package quagga

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const ripID = "quagga_rip"

type ripResourceModel struct {
	Enabled           types.Bool  `tfsdk:"enabled"`
	Version           types.Int64 `tfsdk:"version"`
	Networks          types.Set   `tfsdk:"networks"`
	PassiveInterfaces types.Set   `tfsdk:"passive_interfaces"`
	Redistribute      types.Set   `tfsdk:"redistribute"`
	DefaultMetric     types.Int64 `tfsdk:"default_metric"`

	Id types.String `tfsdk:"id"`
}

func ripResourceSchema() schema.Schema {
	version := schema.Int64Attribute{
		MarkdownDescription: "Choose your RIP version (1 or 2). 1 is classful, 2 supports CIDR. OPNsense defaults to `2`. Unset keeps the current value.",
		Optional:            true,
		Computed:            true,
		PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
		Validators:          []validator.Int64{int64validator.Between(1, 2)},
	}
	redistribute := keepSet("Select other routing sources, which should be redistributed to the other nodes: `bgp`, `connected`, `kernel`, `ospf`, `static`. A good choice is `connected` to automatically redistribute all locally attached routes to other routers with RIP. Otherwise use `networks` to manually insert networks to distribute.")
	redistribute.Validators = []validator.Set{setvalidator.ValueStringsAre(stringvalidator.OneOf("bgp", "connected", "kernel", "ospf", "static"))}

	return schema.Schema{
		MarkdownDescription: "FRR RIP settings (Routing > RIP). Requires the `os-frr` plugin, and `opnsense_quagga_settings` must be enabled for RIP to run. " +
			frrDaemonRestartNote + " " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + ripID + "\"`); " +
			"destroying it only removes it from state and leaves RIP as it is.",
		Attributes: map[string]schema.Attribute{
			"enabled":            tools.KeepBool("This will activate the RIP service. OPNsense defaults to `false`."),
			"version":            version,
			"networks":           keepSet("Enter your networks in CIDR notation like `127.0.0.0/8`."),
			"passive_interfaces": keepSet("Select the interfaces, where no RIP packets should be sent to, (e.g., `wan`)."),
			"redistribute":       redistribute,
			"default_metric":     keepInt("Set the default metric to a value between 1 and 16. Routes with lower metrics will be preferred, while higher metrics indicate less preferred or distant paths."),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + ripID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertRIPSchemaToStruct(d *ripResourceModel) (*quagga.QuaggaRIP, error) {
	return &quagga.QuaggaRIP{
		Enabled:           tools.BoolToString(d.Enabled.ValueBool()),
		Version:           tools.Int64ToString(d.Version.ValueInt64()),
		Networks:          api.SelectedMapList(tools.SetToStringSlice(d.Networks)),
		PassiveInterfaces: api.SelectedMapList(tools.SetToStringSlice(d.PassiveInterfaces)),
		Redistribute:      api.SelectedMapList(tools.SetToStringSlice(d.Redistribute)),
		DefaultMetric:     tools.Int64ToStringNegative(d.DefaultMetric.ValueInt64()),
	}, nil
}

func convertRIPStructToSchema(d *quagga.QuaggaRIP) (*ripResourceModel, error) {
	return &ripResourceModel{
		Enabled:           types.BoolValue(tools.StringToBool(d.Enabled)),
		Version:           types.Int64Value(tools.StringToInt64(d.Version)),
		Networks:          tools.StringSliceToSet(d.Networks),
		PassiveInterfaces: tools.StringSliceToSet(d.PassiveInterfaces),
		Redistribute:      tools.StringSliceToSet(d.Redistribute),
		DefaultMetric:     types.Int64Value(tools.StringToInt64(d.DefaultMetric)),
		Id:                types.StringValue(ripID),
	}, nil
}

// ripDefinition is opnsense_quagga_rip, a singleton.
var ripDefinition = generic.Definition[quagga.QuaggaRIP, ripResourceModel]{
	ServiceName: "quagga",
	TypeName:    "rip",

	ResourceSchema:   ripResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ripResourceSchema()),

	FromModel: convertRIPSchemaToStruct,
	ToModel:   convertRIPStructToSchema,

	GetID: func(*ripResourceModel) types.String { return types.StringValue(ripID) },
	SetID: func(m *ripResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*quagga.QuaggaRIP, error) {
		result, err := c.Quagga().RIPGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.RIP, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *quagga.QuaggaRIP) error {
		res, err := c.Quagga().RIPSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the RIP settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Quagga().Client().ReconfigureService(ctx, "/quagga/service/reconfigure")
	},
}
