package zerotier

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/zerotier"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "zerotier_settings"

type settingsResourceModel struct {
	Enabled        types.Bool   `tfsdk:"enabled"`
	APIAccessToken types.String `tfsdk:"api_access_token"`
	LocalConf      types.String `tfsdk:"local_conf"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	const keep = " Unset keeps the current value."
	keepString := func(desc string, v ...validator.String) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: v}
	}
	token := keepString("Access Token used for the Zerotier API service. OPNsense stores it in plain text and returns it from the API.")
	token.Sensitive = true

	return schema.Schema{
		MarkdownDescription: "ZeroTier settings (VPN > Zerotier > Settings). Requires the `os-zerotier` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state. Saving starts or stops ZeroTier right away. " +
			"ZeroTier networks have no resource: the plugin refuses to delete a network while ZeroTier is disabled.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "This will activate the Zerotier service. ZeroTier then connects to its root servers and joins the enabled networks." + keep,
				Optional:            true, Computed: true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"api_access_token": token,
			"local_conf": keepString("A JSON document containing configuration options that apply to the local node. OPNsense reads an empty document back as `{}`, so use `{}` for none.",
				stringvalidator.LengthAtLeast(1)),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// settingsDefinition is opnsense_zerotier_settings, a singleton: the generic
// package turns create into an import hint and delete into a state-only removal.
var settingsDefinition = generic.Definition[zerotier.Settings, settingsResourceModel]{
	ServiceName: "zerotier",
	TypeName:    "settings",

	ResourceSchema:   settingsResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(settingsResourceSchema()),

	FromModel: func(d *settingsResourceModel) (*zerotier.Settings, error) {
		return &zerotier.Settings{
			Enabled:        tools.BoolToString(d.Enabled.ValueBool()),
			ApiAccessToken: d.APIAccessToken.ValueString(),
			LocalConf:      d.LocalConf.ValueString(),
		}, nil
	},
	ToModel: func(d *zerotier.Settings) (*settingsResourceModel, error) {
		return &settingsResourceModel{
			Enabled:        types.BoolValue(tools.StringToBool(d.Enabled)),
			APIAccessToken: types.StringValue(d.ApiAccessToken),
			LocalConf:      types.StringValue(d.LocalConf),
			Id:             types.StringValue(settingsID),
		}, nil
	},

	GetID: func(*settingsResourceModel) types.String { return types.StringValue(settingsID) },
	SetID: func(m *settingsResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*zerotier.Settings, error) {
		result, err := c.Zerotier().SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Zerotier, nil
	},
	// set saves and then starts or stops ZeroTier itself; its result is that
	// command's output, and "failed" only when the request had no settings.
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *zerotier.Settings) error {
		res, err := c.Zerotier().SettingsSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result == "failed" {
			return fmt.Errorf("OPNsense did not save the ZeroTier settings: %+v", res)
		}
		return nil
	},
}
