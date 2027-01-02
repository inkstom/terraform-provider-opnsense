package chrony

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/chrony"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "chrony_settings"

type settingsResourceModel struct {
	Enabled           types.Bool   `tfsdk:"enabled"`
	Port              types.Int64  `tfsdk:"port"`
	NtsClient         types.Bool   `tfsdk:"nts_client"`
	NtsIgnoreCertTime types.Bool   `tfsdk:"nts_ignore_cert_time"`
	Peers             types.Set    `tfsdk:"peers"`
	FallbackPeer      types.String `tfsdk:"fallback_peer"`
	AllowedNetworks   types.Set    `tfsdk:"allowed_networks"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	const keep = " Unset keeps the current value."
	keepBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
	}
	keepSet := func(desc string, v ...validator.Set) schema.SetAttribute {
		return schema.SetAttribute{MarkdownDescription: desc + keep, ElementType: types.StringType, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}, Validators: v}
	}

	return schema.Schema{
		MarkdownDescription: "Chrony settings (Services > Chrony). Requires the `os-chrony` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled": keepBool("Enable Chrony time daemon. OPNsense defaults to `false`."),
			"port": schema.Int64Attribute{
				MarkdownDescription: "Set the port chrony listen to. OPNsense defaults to `323`." + keep,
				Optional:            true, Computed: true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
				Validators:    []validator.Int64{int64validator.Between(1, 65535)},
			},
			"nts_client":           keepBool("Enable NTS in client mode. This will add another layer of security for peers when OPNsense is the client. Every server in `peers` has to support NTS. OPNsense defaults to `false`."),
			"nts_ignore_cert_time": keepBool("If you run NTS mode you can enable this option in order to ignore wrong time in certificates for the first check. This helps if your system starts with wrong time. OPNsense defaults to `false`."),
			"peers":                keepSet("Set as many NTP peers you need: host names or IP addresses. OPNsense defaults to `[\"0.opnsense.pool.ntp.org\"]`.", setvalidator.SizeAtLeast(1)),
			"fallback_peer": schema.StringAttribute{
				MarkdownDescription: "Set fallback peer if you use NTS and your system starts with wrong time. Best to only use this for internal trusted peers. `\"\"` clears it." + keep,
				Optional:            true, Computed: true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"allowed_networks": keepSet("Set the networks allowed to synchronize time with this server. If this value is not set it will also not listen to the port and just synchronize the time for itself. `[]` clears it."),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*chrony.General, error) {
	return &chrony.General{
		Enabled:         tools.BoolToString(d.Enabled.ValueBool()),
		Port:            tools.Int64ToString(d.Port.ValueInt64()),
		NtsClient:       tools.BoolToString(d.NtsClient.ValueBool()),
		NtsNoCert:       tools.BoolToString(d.NtsIgnoreCertTime.ValueBool()),
		Peers:           api.SelectedMapList(tools.SetToStringSlice(d.Peers)),
		FallbackPeers:   d.FallbackPeer.ValueString(),
		AllowedNetworks: api.SelectedMapList(tools.SetToStringSlice(d.AllowedNetworks)),
	}, nil
}

func convertSettingsStructToSchema(d *chrony.General) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:           types.BoolValue(tools.StringToBool(d.Enabled)),
		Port:              types.Int64Value(tools.StringToInt64(d.Port)),
		NtsClient:         types.BoolValue(tools.StringToBool(d.NtsClient)),
		NtsIgnoreCertTime: types.BoolValue(tools.StringToBool(d.NtsNoCert)),
		Peers:             tools.StringSliceToSet(d.Peers),
		FallbackPeer:      types.StringValue(d.FallbackPeers),
		AllowedNetworks:   tools.StringSliceToSet(d.AllowedNetworks),
		Id:                types.StringValue(settingsID),
	}, nil
}
