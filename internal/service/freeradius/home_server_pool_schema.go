package freeradius

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type homeServerPoolResourceModel struct {
	Enabled       types.Bool   `tfsdk:"enabled"`
	Name          types.String `tfsdk:"name"`
	Type          types.String `tfsdk:"type"`
	VirtualServer types.String `tfsdk:"virtual_server"`
	HomeServers   types.Set    `tfsdk:"home_servers"`
	Fallback      types.String `tfsdk:"fallback"`

	Id types.String `tfsdk:"id"`
}

func homeServerPoolResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A FreeRADIUS proxy home server pool (Services > FreeRADIUS > Proxy > Home Server Pools). Requires the `os-freeradius` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":        tools.OptBool("This will enable or disable the home server pool.", true),
			"name":           schema.StringAttribute{MarkdownDescription: "Set the name of Home Server Pool.", Required: true},
			"type":           optString("Set the type of pool. One of `fail-over`, `load-balance`, `client-balance`, `client-port-balance`, `keyed-balance`.", "fail-over", stringvalidator.OneOf("fail-over", "load-balance", "client-balance", "client-port-balance", "keyed-balance")),
			"virtual_server": optString("A virtual_server may be specified here. os-freeradius renders an empty value as an invalid line and radiusd then fails to start, so set it while the pool is enabled (e.g. `default`).", ""),
			"home_servers":   schema.SetAttribute{MarkdownDescription: "Names of the home servers in the pool. OPNsense stores them in lower case.", ElementType: types.StringType, Required: true, Validators: []validator.Set{setvalidator.ValueStringsAre(stringvalidator.RegexMatches(regexp.MustCompile(`^[a-z0-9.:\[\]\-/]+$`), "must be lower case letters, digits and .:[]-/"))}},
			"fallback":       optString("If ALL home servers are dead, then this \"fallback\" home server is used.", ""),
			"id":             schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the home server pool.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertHomeServerPoolSchemaToStruct(d *homeServerPoolResourceModel) (*freeradius.HomeServerPool, error) {
	return &freeradius.HomeServerPool{
		Enabled:       tools.BoolToString(d.Enabled.ValueBool()),
		Name:          d.Name.ValueString(),
		Type:          api.SelectedMap(d.Type.ValueString()),
		VirtualServer: d.VirtualServer.ValueString(),
		HomeServers:   api.SelectedMapList(tools.SetToStringSlice(d.HomeServers)),
		Fallback:      d.Fallback.ValueString(),
	}, nil
}

func convertHomeServerPoolStructToSchema(d *freeradius.HomeServerPool) (*homeServerPoolResourceModel, error) {
	return &homeServerPoolResourceModel{
		Enabled:       types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:          types.StringValue(d.Name),
		Type:          types.StringValue(string(d.Type)),
		VirtualServer: types.StringValue(d.VirtualServer),
		HomeServers:   tools.StringSliceToSet(d.HomeServers),
		Fallback:      types.StringValue(d.Fallback),
	}, nil
}
