package unbound

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/unbound"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// hostOverrideResourceModel describes the resource data model.
type hostOverrideResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Hostname    types.String `tfsdk:"hostname"`
	Domain      types.String `tfsdk:"domain"`
	Type        types.String `tfsdk:"type"`
	Server      types.String `tfsdk:"server"`
	Description types.String `tfsdk:"description"`

	MXPriority types.Int64  `tfsdk:"mx_priority"`
	MXDomain   types.String `tfsdk:"mx_host"`

	TTL types.Int64 `tfsdk:"ttl"`

	TXTData types.String `tfsdk:"txt_data"`
	AddPTR  types.Bool   `tfsdk:"add_ptr"`

	Id types.String `tfsdk:"id"`
}

func hostOverrideResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Host overrides can be used to change DNS results from client queries or to add custom DNS records.",

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable the override for this host. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"hostname": schema.StringAttribute{
				MarkdownDescription: "Name of the host, without the domain part. Use `*` to create a wildcard entry.",
				Required:            true,
			},
			"domain": schema.StringAttribute{
				MarkdownDescription: "Domain of the host, e.g. example.com",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Type of resource record. Available values: `A`, `AAAA`, `MX`, `TXT`. Defaults to `A`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("A"),
				Validators: []validator.String{
					stringvalidator.OneOf("A", "AAAA", "MX", "TXT"),
				},
			},
			"server": schema.StringAttribute{
				MarkdownDescription: "IP address of the host, e.g. 192.168.100.100 or fd00:abcd::1. Must be set when `type` is `A` or `AAAA`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"mx_priority": schema.Int64Attribute{
				MarkdownDescription: "Priority of MX record, e.g. 10. Must be set when `type` is `MX`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(-1),
				Validators: []validator.Int64{
					int64validator.AlsoRequires(path.Expressions{
						path.MatchRoot("mx_host"),
					}...),
				},
			},
			"mx_host": schema.StringAttribute{
				MarkdownDescription: "Host name of MX host, e.g. mail.example.com. Must be set when `type` is `MX`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				Validators: []validator.String{
					stringvalidator.AlsoRequires(path.Expressions{
						path.MatchRoot("mx_priority"),
					}...),
				},
			},
			"ttl": schema.Int64Attribute{
				MarkdownDescription: "TTL of the host in seconds, e.g. 3600. Set to `-1` to use Unbound's default. Requires OPNsense 25.7 or later. Defaults to `-1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(-1),
				Validators: []validator.Int64{
					int64validator.Between(-1, 2147483647),
				},
			},
			"txt_data": schema.StringAttribute{
				MarkdownDescription: "Text of the TXT record, at most 255 characters. Must be set when `type` is `TXT`. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				Validators: []validator.String{
					stringvalidator.LengthAtMost(255),
				},
			},
			"add_ptr": schema.BoolAttribute{
				MarkdownDescription: "Add PTR record for this host, please note there can only be a single active PTR record per target address. When unset, the value on the firewall is kept; new host overrides get `true`.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Optional:            true,
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the host override.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func hostOverrideDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Host overrides can be used to change DNS results from client queries or to add custom DNS records.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the resource.",
				Required:            true,
			},
			"enabled": dschema.BoolAttribute{
				MarkdownDescription: "Whether this route is enabled.",
				Computed:            true,
			},
			"description": dschema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Computed:            true,
			},
			"hostname": dschema.StringAttribute{
				MarkdownDescription: "Name of the host, without the domain part. Use `*` to create a wildcard entry.",
				Computed:            true,
			},
			"domain": dschema.StringAttribute{
				MarkdownDescription: "Domain of the host, e.g. example.com",
				Computed:            true,
			},
			"type": dschema.StringAttribute{
				MarkdownDescription: "Type of resource record. Available values: `A`, `AAAA`, `MX`, `TXT`.",
				Computed:            true,
			},
			"server": dschema.StringAttribute{
				MarkdownDescription: "IP address of the host, e.g. 192.168.100.100 or fd00:abcd::1.",
				Computed:            true,
			},
			"mx_priority": dschema.Int64Attribute{
				MarkdownDescription: "Priority of MX record, e.g. 10.",
				Computed:            true,
			},
			"mx_host": dschema.StringAttribute{
				MarkdownDescription: "Host name of MX host, e.g. mail.example.com.",
				Computed:            true,
			},
			"ttl": dschema.Int64Attribute{
				MarkdownDescription: "TTL of the host in seconds, or `-1` when Unbound's default applies.",
				Computed:            true,
			},
			"txt_data": dschema.StringAttribute{
				MarkdownDescription: "Text of the TXT record.",
				Computed:            true,
			},
			"add_ptr": dschema.BoolAttribute{
				MarkdownDescription: "Whether a PTR record is added for this host.",
				Computed:            true,
			},
		},
	}
}

func convertHostOverrideSchemaToStruct(d *hostOverrideResourceModel) (*unbound.HostOverride, error) {
	return &unbound.HostOverride{
		Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
		Hostname:    d.Hostname.ValueString(),
		Domain:      d.Domain.ValueString(),
		Type:        api.SelectedMap(d.Type.ValueString()),
		Server:      d.Server.ValueString(),
		MXDomain:    d.MXDomain.ValueString(),
		MXPriority:  tools.Int64ToStringNegative(d.MXPriority.ValueInt64()),
		TTL:         tools.Int64ToStringNegative(d.TTL.ValueInt64()),
		TxtData:     new(d.TXTData.ValueString()),
		AddPtr:      tools.BoolOrEmpty(d.AddPTR),
		Description: d.Description.ValueString(),
	}, nil
}

func convertHostOverrideStructToSchema(d *unbound.HostOverride) (*hostOverrideResourceModel, error) {
	return &hostOverrideResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Hostname:    types.StringValue(d.Hostname),
		Domain:      types.StringValue(d.Domain),
		Type:        types.StringValue(d.Type.String()),
		Server:      types.StringValue(d.Server),
		MXPriority:  types.Int64Value(tools.StringToInt64(d.MXPriority)),
		MXDomain:    types.StringValue(d.MXDomain),
		TTL:         types.Int64Value(tools.StringToInt64(d.TTL)),
		TXTData:     types.StringValue(deref(d.TxtData)),
		AddPTR:      types.BoolValue(tools.StringToBool(d.AddPtr)),
		Description: tools.StringOrNull(d.Description),
	}, nil
}

// deref returns the value p points to, or the zero value when the client left the field out.
func deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}
