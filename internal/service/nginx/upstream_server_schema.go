package nginx

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type upstreamServerResourceModel struct {
	Description types.String `tfsdk:"description"`
	Server      types.String `tfsdk:"server"`
	Port        types.Int64  `tfsdk:"port"`
	Priority    types.Int64  `tfsdk:"priority"`
	MaxConns    types.Int64  `tfsdk:"max_conns"`
	MaxFails    types.Int64  `tfsdk:"max_fails"`
	FailTimeout types.Int64  `tfsdk:"fail_timeout"`
	Mode        types.String `tfsdk:"mode"`

	Id types.String `tfsdk:"id"`
}

func upstreamServerResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A server that nginx upstreams balance requests to (Services > Nginx > Configuration > Upstream > Upstream Server). Requires the `os-nginx` plugin.",
		Attributes: map[string]schema.Attribute{
			"description":  schema.StringAttribute{MarkdownDescription: "Description of the upstream server.", Required: true},
			"server":       schema.StringAttribute{MarkdownDescription: "Hostname or IP address of the server.", Required: true},
			"port":         schema.Int64Attribute{MarkdownDescription: "Port of the server.", Required: true, Validators: []validator.Int64{int64validator.Between(1, 65535)}},
			"priority":     schema.Int64Attribute{MarkdownDescription: "Server weight for the load balancing algorithm.", Required: true, Validators: []validator.Int64{int64validator.AtLeast(0)}},
			"max_conns":    optInt("Maximum number of simultaneous active connections to the server."),
			"max_fails":    optInt("Number of failed attempts within `fail_timeout` after which the server is considered unavailable."),
			"fail_timeout": optInt("Time in seconds in which `max_fails` must happen, and for which the server is then considered unavailable."),
			"mode":         optString("Do Not Use: `down` marks the server as permanently unreachable, `backup` only uses it when the other servers are unavailable. `\"\"` uses it normally. One of `\"\"`, `down`, `backup`.", "", stringvalidator.OneOf("", "down", "backup")),
			"id":           schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the upstream server.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertUpstreamServerSchemaToStruct(d *upstreamServerResourceModel) (*nginx.UpstreamServer, error) {
	return &nginx.UpstreamServer{
		Description: d.Description.ValueString(),
		Server:      d.Server.ValueString(),
		Port:        tools.Int64ToString(d.Port.ValueInt64()),
		Priority:    tools.Int64ToString(d.Priority.ValueInt64()),
		MaxConns:    tools.IntOrEmpty(d.MaxConns),
		MaxFails:    tools.IntOrEmpty(d.MaxFails),
		FailTimeout: tools.IntOrEmpty(d.FailTimeout),
		NoUse:       api.SelectedMap(d.Mode.ValueString()),
	}, nil
}

func convertUpstreamServerStructToSchema(d *nginx.UpstreamServer) (*upstreamServerResourceModel, error) {
	return &upstreamServerResourceModel{
		Description: types.StringValue(d.Description),
		Server:      types.StringValue(d.Server),
		Port:        types.Int64Value(tools.StringToInt64(d.Port)),
		Priority:    types.Int64Value(tools.StringToInt64(d.Priority)),
		MaxConns:    tools.StringToInt64Null(d.MaxConns),
		MaxFails:    tools.StringToInt64Null(d.MaxFails),
		FailTimeout: tools.StringToInt64Null(d.FailTimeout),
		Mode:        types.StringValue(d.NoUse.String()),
	}, nil
}
