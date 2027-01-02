package unbound

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/unbound"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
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

// forwardResourceModel describes the resource data model.
type forwardResourceModel struct {
	Enabled    types.Bool   `tfsdk:"enabled"`
	Domain     types.String `tfsdk:"domain"`
	Type       types.String `tfsdk:"type"`
	ServerIP   types.String `tfsdk:"server_ip"`
	ServerPort types.Int64  `tfsdk:"server_port"`
	VerifyCN   types.String `tfsdk:"verify_cn"`

	ForwardFirst       types.Bool   `tfsdk:"forward_first"`
	ForwardTCPUpstream types.Bool   `tfsdk:"forward_tcp_upstream"`
	Description        types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func forwardResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Query Forwarding section allows for entering arbitrary nameservers to forward queries to. Can forward queries normally, or over TLS.",

		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this query forward.  Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"domain": schema.StringAttribute{
				MarkdownDescription: "If a domain is entered here, queries for this specific domain will be forwarded to the specified server. Set to `\"\"` to forward all queries to the specified server.",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Type of forward. Available values: `query`, `dot`. Defaults to `query`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("query"),
				Validators: []validator.String{
					stringvalidator.OneOf("query", "dot"),
				},
			},
			"server_ip": schema.StringAttribute{
				MarkdownDescription: "IP address of DNS server to forward all requests.",
				Required:            true,
			},
			"server_port": schema.Int64Attribute{
				MarkdownDescription: "Port of DNS server, for usual DNS use `53`, if you use DoT set it to `853`. Defaults to `53`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(53),
			},
			"verify_cn": schema.StringAttribute{
				MarkdownDescription: "The Common Name of the DNS server (e.g. `dns.example.com`). This field is required to verify its TLS certificate. DNS-over-TLS is susceptible to man-in-the-middle attacks unless certificates can be verified. Set to `\"\"` to accept self-signed yet also potentially fraudulent certificates. Must be set when `type` is `dot`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"forward_first": schema.BoolAttribute{
				MarkdownDescription: "If a forwarded query is met with a SERVFAIL error, and this option is enabled, Unbound will fall back to normal recursive resolution for this query as if no query forwarding had been specified. The fallback will only occur after a delay, so consider refining any server timeouts as needed. Please note this setting applies to the domain, so when multiple forwarders are defined for the same domain, all are assumed to use this setting. When unset, the value on the firewall is kept; new forwards get `false`.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"forward_tcp_upstream": schema.BoolAttribute{
				MarkdownDescription: "Upstream queries use TCP only for transport regardless of global flag tcp-upstream. Please note this setting applies to the domain, so when multiple forwarders are defined for the same domain, all are assumed to use tcp only. When unset, the value on the firewall is kept; new forwards get `false`.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "You may enter a description here for your reference (not parsed). When unset, the value on the firewall is kept.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the forward.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func forwardDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Query Forwarding section allows for entering arbitrary nameservers to forward queries to. Can forward queries normally, or over TLS.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the resource.",
				Required:            true,
			},
			"enabled": dschema.BoolAttribute{
				MarkdownDescription: "Whether this route is enabled.",
				Computed:            true,
			},
			"domain": dschema.StringAttribute{
				MarkdownDescription: "If a domain is entered here, queries for this specific domain will be forwarded to the specified server.",
				Computed:            true,
			},
			"type": dschema.StringAttribute{
				MarkdownDescription: "Type of forward. Available values: `query`, `dot`.",
				Computed:            true,
			},
			"server_ip": dschema.StringAttribute{
				MarkdownDescription: "IP address of DNS server to forward all requests.",
				Computed:            true,
			},
			"server_port": dschema.Int64Attribute{
				MarkdownDescription: "Port of DNS server, for usual DNS use `53`, if you use DoT set it to `853`.",
				Computed:            true,
			},
			"verify_cn": dschema.StringAttribute{
				MarkdownDescription: "The Common Name of the DNS server (e.g. `dns.example.com`). This field is required to verify its TLS certificate. DNS-over-TLS is susceptible to man-in-the-middle attacks unless certificates can be verified.",
				Computed:            true,
			},
			"forward_first": dschema.BoolAttribute{
				MarkdownDescription: "Whether Unbound falls back to normal recursive resolution when a forwarded query gets a SERVFAIL error.",
				Computed:            true,
			},
			"forward_tcp_upstream": dschema.BoolAttribute{
				MarkdownDescription: "Whether upstream queries use TCP only for transport.",
				Computed:            true,
			},
			"description": dschema.StringAttribute{
				MarkdownDescription: "Description for your reference.",
				Computed:            true,
			},
		},
	}
}

// OPNsense's own enum for this field is "forward"/"dot". The schema exposes
// "query"/"dot" instead, since this is the opnsense_unbound_forward
// resource and a "type = forward" attribute on a "forward" resource reads
// oddly. These two functions are the only place that translates between them.
func typeToAPI(t string) string {
	if t == "query" {
		return "forward"
	}
	return t
}

func typeFromAPI(t string) string {
	if t == "forward" {
		return "query"
	}
	return t
}

func convertForwardSchemaToStruct(d *forwardResourceModel) (*unbound.Forward, error) {
	return &unbound.Forward{
		Enabled:  tools.BoolToString(d.Enabled.ValueBool()),
		Domain:   d.Domain.ValueString(),
		Type:     api.SelectedMap(typeToAPI(d.Type.ValueString())),
		Server:   d.ServerIP.ValueString(),
		Port:     tools.Int64ToString(d.ServerPort.ValueInt64()),
		VerifyCN: d.VerifyCN.ValueString(),

		ForwardFirst:       tools.BoolOrEmpty(d.ForwardFirst),
		ForwardTcpUpstream: tools.BoolOrEmpty(d.ForwardTCPUpstream),
		Description:        d.Description.ValueStringPointer(),
	}, nil
}

func convertForwardStructToSchema(d *unbound.Forward) (*forwardResourceModel, error) {
	return &forwardResourceModel{
		Enabled:    types.BoolValue(tools.StringToBool(d.Enabled)),
		Domain:     types.StringValue(d.Domain),
		Type:       types.StringValue(typeFromAPI(d.Type.String())),
		ServerIP:   types.StringValue(d.Server),
		ServerPort: types.Int64Value(tools.StringToInt64(d.Port)),
		VerifyCN:   types.StringValue(d.VerifyCN),

		ForwardFirst:       types.BoolValue(tools.StringToBool(d.ForwardFirst)),
		ForwardTCPUpstream: types.BoolValue(tools.StringToBool(d.ForwardTcpUpstream)),
		Description:        types.StringValue(deref(d.Description)),
	}, nil
}
