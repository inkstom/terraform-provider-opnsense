package haproxy

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type fastcgiApplicationResourceModel struct {
	Enabled              types.Bool   `tfsdk:"enabled"`
	Name                 types.String `tfsdk:"name"`
	Description          types.String `tfsdk:"description"`
	Docroot              types.String `tfsdk:"docroot"`
	Index                types.String `tfsdk:"index"`
	PathInfo             types.String `tfsdk:"path_info"`
	LogStderr            types.Bool   `tfsdk:"log_stderr"`
	KeepConnection       types.Bool   `tfsdk:"keep_connection"`
	GetValues            types.Bool   `tfsdk:"get_values"`
	MultiplexConnections types.Bool   `tfsdk:"multiplex_connections"`
	MaxRequests          types.Int64  `tfsdk:"max_requests"`
	RuleIDs              types.List   `tfsdk:"rule_ids"`

	Id types.String `tfsdk:"id"`
}

func fastcgiApplicationResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A HAProxy FastCGI application (Services > HAProxy > Settings > Advanced > FastCGI Applications). Backends use it to talk FastCGI to their servers. Requires the `os-haproxy` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this FastCGI application. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name to identify this FastCGI application.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description for this FastCGI application. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"docroot": schema.StringAttribute{
				MarkdownDescription: "Define the document root on the remote host. It will be used to build the default value of FastCGI parameters SCRIPT_FILENAME and PATH_TRANSLATED. It is a mandatory setting.",
				Required:            true,
			},
			"index": schema.StringAttribute{
				MarkdownDescription: "Define the script name that will be appended after an URI that ends with a slash (\"/\") to set the default value of the FastCGI parameter SCRIPT_NAME. It is an optional setting. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"path_info": schema.StringAttribute{
				MarkdownDescription: "Define a regular expression to extract the script-name and the path-info from the URL-decoded path, see HAProxy's documentation for further details and examples. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"log_stderr": schema.BoolAttribute{
				MarkdownDescription: "Enable logging of STDERR messages reported by the FastCGI application. It is an optional setting. By default STDERR messages are ignored. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"keep_connection": schema.BoolAttribute{
				MarkdownDescription: "Instruct the FastCGI application to keep the connection open after sending a response. If disabled, the FastCGI application closes the connection after responding to a request. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"get_values": schema.BoolAttribute{
				MarkdownDescription: "Enable the retrieval of variables about connection management from the FastCGI application by sending the record FCGI_GET_VALUES on connection establishment. Some FastCGI applications do not support this feature and others close the connection immediately after sending their response. As a result, this option is disabled by default. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"multiplex_connections": schema.BoolAttribute{
				MarkdownDescription: "Enable the support for connection multiplexing. This option may be overwritten if the variable FCGI_MPXS_CONNS is retrieved during connection establishment. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"max_requests": schema.Int64Attribute{
				MarkdownDescription: "Define the maximum number of concurrent requests this application will accept. This option may be overwritten if the variable FCGI_MAX_REQS is retrieved during connection establishment. Furthermore, if the application does not support connection multiplexing, this option will be ignored. `-1` leaves it empty. Defaults to `-1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(-1),
				Validators:          []validator.Int64{int64validator.Between(-1, 100000)},
			},
			"rule_ids": schema.ListAttribute{
				MarkdownDescription: "Choose rules to be included in this FastCGI application. Only FastCGI rules are supported. UUIDs of HAProxy rules of a `fcgi_*` type, in order; `opnsense_haproxy_rule` doesn't offer those types, so they come from outside Terraform. Defaults to `[]`.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             listdefault.StaticValue(tools.EmptyListValue(types.StringType)),
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the FastCGI application.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertFastcgiApplicationSchemaToStruct(d *fastcgiApplicationResourceModel) (*haproxy.Fcgi, error) {
	return &haproxy.Fcgi{
		Enabled:       tools.BoolToString(d.Enabled.ValueBool()),
		Name:          d.Name.ValueString(),
		Description:   d.Description.ValueString(),
		Docroot:       d.Docroot.ValueString(),
		Index:         d.Index.ValueString(),
		PathInfo:      d.PathInfo.ValueString(),
		LogStderr:     tools.BoolToString(d.LogStderr.ValueBool()),
		KeepConn:      tools.BoolToString(d.KeepConnection.ValueBool()),
		GetValues:     tools.BoolToString(d.GetValues.ValueBool()),
		MpxsConns:     tools.BoolToString(d.MultiplexConnections.ValueBool()),
		MaxReqs:       tools.Int64ToStringNegative(d.MaxRequests.ValueInt64()),
		LinkedActions: api.SelectedMapListOrdered(tools.ListToStringSlice(d.RuleIDs)),
	}, nil
}

func convertFastcgiApplicationStructToSchema(d *haproxy.Fcgi) (*fastcgiApplicationResourceModel, error) {
	return &fastcgiApplicationResourceModel{
		Enabled:              types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:                 types.StringValue(d.Name),
		Description:          types.StringValue(d.Description),
		Docroot:              types.StringValue(d.Docroot),
		Index:                types.StringValue(d.Index),
		PathInfo:             types.StringValue(d.PathInfo),
		LogStderr:            types.BoolValue(tools.StringToBool(d.LogStderr)),
		KeepConnection:       types.BoolValue(tools.StringToBool(d.KeepConn)),
		GetValues:            types.BoolValue(tools.StringToBool(d.GetValues)),
		MultiplexConnections: types.BoolValue(tools.StringToBool(d.MpxsConns)),
		MaxRequests:          types.Int64Value(tools.StringToInt64(d.MaxReqs)),
		RuleIDs:              tools.StringSliceToList(d.LinkedActions),
	}, nil
}
