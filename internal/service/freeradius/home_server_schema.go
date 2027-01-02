package freeradius

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type homeServerResourceModel struct {
	Enabled             types.Bool   `tfsdk:"enabled"`
	Name                types.String `tfsdk:"name"`
	Type                types.String `tfsdk:"type"`
	AddressType         types.String `tfsdk:"address_type"`
	IPv4Address         types.String `tfsdk:"ipv4_address"`
	IPv6Address         types.String `tfsdk:"ipv6_address"`
	VirtualServer       types.String `tfsdk:"virtual_server"`
	Port                types.Int64  `tfsdk:"port"`
	Protocol            types.String `tfsdk:"protocol"`
	Secret              types.String `tfsdk:"secret"`
	SourceAddress       types.String `tfsdk:"source_address"`
	ResponseWindow      types.Int64  `tfsdk:"response_window"`
	NoResponseFail      types.Bool   `tfsdk:"no_response_fail"`
	ZombiePeriod        types.Int64  `tfsdk:"zombie_period"`
	ReviveInterval      types.Int64  `tfsdk:"revive_interval"`
	StatusCheck         types.String `tfsdk:"status_check"`
	CheckInterval       types.Int64  `tfsdk:"check_interval"`
	NumAnswersToAlive   types.Int64  `tfsdk:"num_answers_to_alive"`
	MaxOutstanding      types.Int64  `tfsdk:"max_outstanding"`
	LimitMaxConnections types.Int64  `tfsdk:"limit_max_connections"`
	LimitMaxRequests    types.Int64  `tfsdk:"limit_max_requests"`
	LimitLifetime       types.Int64  `tfsdk:"limit_lifetime"`
	LimitIdleTimeout    types.Int64  `tfsdk:"limit_idle_timeout"`

	Id types.String `tfsdk:"id"`
}

func homeServerResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A FreeRADIUS proxy home server (Services > FreeRADIUS > Proxy > Home Servers). OPNsense returns the secret in plain text. Put every home server in an `opnsense_freeradius_home_server_pool`: once one exists, os-freeradius drops its built-in `localhost` home server, which its default pool still names, and radiusd fails to start. Requires the `os-freeradius` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":               tools.OptBool("This will enable or disable the homeserver setting.", true),
			"name":                  schema.StringAttribute{MarkdownDescription: "Set the name of Home Server.", Required: true},
			"type":                  schema.StringAttribute{MarkdownDescription: "Set type of auth. `authacct` is auth+acct. One of `auth`, `acct`, `authacct`, `coa`.", Required: true, Validators: []validator.String{stringvalidator.OneOf("auth", "acct", "authacct", "coa")}},
			"address_type":          optString("Set type of address. One of `ipv4`, `ipv6`, `virtual_server`.", "ipv4", stringvalidator.OneOf("ipv4", "ipv6", "virtual_server")),
			"ipv4_address":          optString("Set the ip address.", ""),
			"ipv6_address":          optString("Set the ip v6 address.", ""),
			"virtual_server":        optString("Set the virtual server address.", ""),
			"port":                  optInt("Set the port.", 1812, int64validator.Between(1, 65535)),
			"protocol":              optString("Set the protocol. One of `udp`, `tcp`.", "udp", stringvalidator.OneOf("udp", "tcp")),
			"secret":                tools.Sensitive(optString("Set the secret.", "")),
			"source_address":        optString("Source IP address. os-freeradius renders an empty value as an invalid `src_ipaddr` line and radiusd then fails to start, so set it while the home server is enabled (`0.0.0.0` lets the system choose).", ""),
			"response_window":       optInt("Response Window from 5 to 60.", 20, int64validator.Between(5, 60)),
			"no_response_fail":      tools.OptBool("No Response Fail.", false),
			"zombie_period":         optInt("Zombie Period from 20 to 120.", 40, int64validator.Between(20, 120)),
			"revive_interval":       optInt("Revive interval from 60 to 3600.", 120, int64validator.Between(60, 3600)),
			"status_check":          optString("Status Check. One of `none`, `status-server`, `request`.", "status-server", stringvalidator.OneOf("none", "status-server", "request")),
			"check_interval":        optInt("Check Interval from 6 to 120.", 30, int64validator.Between(6, 120)),
			"num_answers_to_alive":  optInt("number of status checks in a row that the home server needs to respond to before it is marked alive. From 3 to 10.", 3, int64validator.Between(3, 10)),
			"max_outstanding":       optInt("Limit the total number of outstanding packets to the home server.", 65536),
			"limit_max_connections": optInt("Limit the number of TCP connections to the home server. Setting this to 0 means \"no limit\".", 16),
			"limit_max_requests":    optInt("Limit the total number of requests sent over one TCP connection. Setting this to 0 means \"no limit\".", 0),
			"limit_lifetime":        optInt("The lifetime, in seconds, of a TCP connection. Setting this to 0 means \"forever\".", 0),
			"limit_idle_timeout":    optInt("The idle timeout, in seconds, of a TCP connection. Setting this to 0 means \"no timeout\".", 0),
			"id":                    schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the home server.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertHomeServerSchemaToStruct(d *homeServerResourceModel) (*freeradius.HomeServer, error) {
	return &freeradius.HomeServer{
		Enabled:             tools.BoolToString(d.Enabled.ValueBool()),
		Name:                d.Name.ValueString(),
		Type:                api.SelectedMap(d.Type.ValueString()),
		AddressType:         api.SelectedMap(d.AddressType.ValueString()),
		IPAddr:              d.IPv4Address.ValueString(),
		IPAddr6:             d.IPv6Address.ValueString(),
		VirtualServer:       d.VirtualServer.ValueString(),
		Port:                tools.Int64ToStringNegative(d.Port.ValueInt64()),
		Proto:               api.SelectedMap(d.Protocol.ValueString()),
		Secret:              d.Secret.ValueString(),
		SourceIP:            d.SourceAddress.ValueString(),
		ResponseWindow:      tools.Int64ToStringNegative(d.ResponseWindow.ValueInt64()),
		NoResponseFail:      tools.BoolToString(d.NoResponseFail.ValueBool()),
		ZombiePeriod:        tools.Int64ToStringNegative(d.ZombiePeriod.ValueInt64()),
		ReviveInterval:      tools.Int64ToStringNegative(d.ReviveInterval.ValueInt64()),
		StatusCheck:         api.SelectedMap(d.StatusCheck.ValueString()),
		CheckInterval:       tools.Int64ToStringNegative(d.CheckInterval.ValueInt64()),
		NumAnswersAlive:     tools.Int64ToStringNegative(d.NumAnswersToAlive.ValueInt64()),
		MaxOutstanding:      tools.Int64ToStringNegative(d.MaxOutstanding.ValueInt64()),
		LimitMaxConnections: tools.Int64ToStringNegative(d.LimitMaxConnections.ValueInt64()),
		LimitMaxRequests:    tools.Int64ToStringNegative(d.LimitMaxRequests.ValueInt64()),
		LimitLifetime:       tools.Int64ToStringNegative(d.LimitLifetime.ValueInt64()),
		LimitIdleTimeout:    tools.Int64ToStringNegative(d.LimitIdleTimeout.ValueInt64()),
	}, nil
}

func convertHomeServerStructToSchema(d *freeradius.HomeServer) (*homeServerResourceModel, error) {
	return &homeServerResourceModel{
		Enabled:             types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:                types.StringValue(d.Name),
		Type:                types.StringValue(string(d.Type)),
		AddressType:         types.StringValue(string(d.AddressType)),
		IPv4Address:         types.StringValue(d.IPAddr),
		IPv6Address:         types.StringValue(d.IPAddr6),
		VirtualServer:       types.StringValue(d.VirtualServer),
		Port:                types.Int64Value(tools.StringToInt64(d.Port)),
		Protocol:            types.StringValue(string(d.Proto)),
		Secret:              types.StringValue(d.Secret),
		SourceAddress:       types.StringValue(d.SourceIP),
		ResponseWindow:      types.Int64Value(tools.StringToInt64(d.ResponseWindow)),
		NoResponseFail:      types.BoolValue(tools.StringToBool(d.NoResponseFail)),
		ZombiePeriod:        types.Int64Value(tools.StringToInt64(d.ZombiePeriod)),
		ReviveInterval:      types.Int64Value(tools.StringToInt64(d.ReviveInterval)),
		StatusCheck:         types.StringValue(string(d.StatusCheck)),
		CheckInterval:       types.Int64Value(tools.StringToInt64(d.CheckInterval)),
		NumAnswersToAlive:   types.Int64Value(tools.StringToInt64(d.NumAnswersAlive)),
		MaxOutstanding:      types.Int64Value(tools.StringToInt64(d.MaxOutstanding)),
		LimitMaxConnections: types.Int64Value(tools.StringToInt64(d.LimitMaxConnections)),
		LimitMaxRequests:    types.Int64Value(tools.StringToInt64(d.LimitMaxRequests)),
		LimitLifetime:       types.Int64Value(tools.StringToInt64(d.LimitLifetime)),
		LimitIdleTimeout:    types.Int64Value(tools.StringToInt64(d.LimitIdleTimeout)),
	}, nil
}
