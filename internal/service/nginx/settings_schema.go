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
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "nginx_settings"

type settingsResourceModel struct {
	Enabled                   types.Bool   `tfsdk:"enabled"`
	AutoblockTTL              types.Int64  `tfsdk:"autoblock_ttl"`
	WebguiLimitNetworks       types.Bool   `tfsdk:"webgui_limit_networks"`
	WorkerProcesses           types.Int64  `tfsdk:"worker_processes"`
	WorkerConnections         types.Int64  `tfsdk:"worker_connections"`
	Sendfile                  types.Bool   `tfsdk:"sendfile"`
	KeepaliveTimeout          types.Int64  `tfsdk:"keepalive_timeout"`
	ResetTimedOut             types.Bool   `tfsdk:"reset_timed_out"`
	DefaultType               types.String `tfsdk:"default_type"`
	ServerNamesHashBucketSize types.Int64  `tfsdk:"server_names_hash_bucket_size"`
	ServerNamesHashMaxSize    types.Int64  `tfsdk:"server_names_hash_max_size"`
	VariablesHashMaxSize      types.Int64  `tfsdk:"variables_hash_max_size"`
	VariablesHashBucketSize   types.Int64  `tfsdk:"variables_hash_bucket_size"`
	AutoblockResponse         types.String `tfsdk:"autoblock_response"`
	LogBannedRequests         types.Bool   `tfsdk:"log_banned_requests"`
	BotUserAgents             types.Set    `tfsdk:"bot_user_agents"`
	HeadersMore               types.Bool   `tfsdk:"headers_more"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Nginx general settings (Services > Nginx > Configuration > General Settings). Requires the `os-nginx` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"nginx_settings\"`); destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":                       tools.KeepBool("Enable nginx."),
			"autoblock_ttl":                 tools.KeepInt("Set autoblock lifetime in minutes. 72 hours by default. Set to 0 for infinite. Please note that setting this to 0 may result in gradual system slowdown and the need to manually clear the entries.", int64validator.AtLeast(0)),
			"webgui_limit_networks":         tools.KeepBool("Limit networks to directly connected networks. Enabling this option is recommended if your nginx instance is reachable via the internet to prevent remote access to the web interface for security reasons. Please note that you can lock yourself out if you are accessing OPNsense via a router without SNAT."),
			"worker_processes":              tools.KeepInt("Set the number of worker processes to run.", int64validator.AtLeast(1)),
			"worker_connections":            tools.KeepInt("Set the maximum connections of each worker.", int64validator.AtLeast(1)),
			"sendfile":                      tools.KeepBool("Enable sendfile support (faster)."),
			"keepalive_timeout":             tools.KeepInt("After this idle time in seconds, the client gets disconnected. `-1` leaves it empty."),
			"reset_timed_out":               tools.KeepBool("Reset timed out connections and connections closed with the non-standard code 444. When the socket is closed, TCP RST is sent to the client, and all memory occupied by this socket is released. This helps avoid keeping an already closed socket with filled buffers in a FIN_WAIT1 state for a long time."),
			"default_type":                  tools.KeepString("This content type is sent if the file extension is unknown."),
			"server_names_hash_bucket_size": tools.KeepInt("Sets the bucket size for the server names hash tables. `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(1))),
			"server_names_hash_max_size":    tools.KeepInt("Sets the maximum size of the server names hash tables. `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(1))),
			"variables_hash_max_size":       tools.KeepInt("Sets the maximum size of the variables hash table. `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(1))),
			"variables_hash_bucket_size":    tools.KeepInt("Sets the bucket size for the variables hash table. `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(1))),
			"autoblock_response":            tools.KeepString("Select a response code for auto-blocking requests (bot user-agent or honeypot location). The default code is 403. 444 is a special response code that closes the connection without a response to the client. One of `403`, `444`.", stringvalidator.OneOf("403", "444")),
			"log_banned_requests":           tools.KeepBool("Log requests that led to auto-blocking (bots and honeypots)."),
			"bot_user_agents":               tools.KeepSet("List of bot user agents that will be used in bot protection. Uses a well known list by default."),
			"headers_more":                  tools.KeepBool("Enable the Headers More module, an enhanced version of the standard headers module. Allows to add, set, or clear any output or input header."),
			"id":                            schema.StringAttribute{Computed: true, MarkdownDescription: "Always `nginx_settings`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*nginx.Settings, error) {
	return &nginx.Settings{
		General: nginx.SettingsGeneral{
			Enabled: tools.BoolToString(d.Enabled.ValueBool()),
			BanTtl:  tools.Int64ToStringNegative(d.AutoblockTTL.ValueInt64()),
		},
		Webgui: nginx.SettingsWebgui{
			Limitnetworks: tools.BoolToString(d.WebguiLimitNetworks.ValueBool()),
		},
		Http: nginx.SettingsHttp{
			Workerprocesses:           tools.Int64ToStringNegative(d.WorkerProcesses.ValueInt64()),
			Workerconnections:         tools.Int64ToStringNegative(d.WorkerConnections.ValueInt64()),
			Sendfile:                  tools.BoolToString(d.Sendfile.ValueBool()),
			KeepaliveTimeout:          tools.Int64ToStringNegative(d.KeepaliveTimeout.ValueInt64()),
			ResetTimedout:             tools.BoolToString(d.ResetTimedOut.ValueBool()),
			DefaultType:               d.DefaultType.ValueString(),
			ServerNamesHashBucketSize: tools.Int64ToStringNegative(d.ServerNamesHashBucketSize.ValueInt64()),
			ServerNamesHashMaxSize:    tools.Int64ToStringNegative(d.ServerNamesHashMaxSize.ValueInt64()),
			VariablesHashMaxSize:      tools.Int64ToStringNegative(d.VariablesHashMaxSize.ValueInt64()),
			VariablesHashBucketSize:   tools.Int64ToStringNegative(d.VariablesHashBucketSize.ValueInt64()),
			BanResponse:               api.SelectedMap(d.AutoblockResponse.ValueString()),
			LogPermBan:                tools.BoolToString(d.LogBannedRequests.ValueBool()),
			BotsUa:                    api.SelectedMapList(tools.SetToStringSlice(d.BotUserAgents)),
			HeadersMoreEnable:         tools.BoolToString(d.HeadersMore.ValueBool()),
		},
	}, nil
}

func convertSettingsStructToSchema(d *nginx.Settings) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:                   types.BoolValue(tools.StringToBool(d.General.Enabled)),
		AutoblockTTL:              types.Int64Value(tools.StringToInt64(d.General.BanTtl)),
		WebguiLimitNetworks:       types.BoolValue(tools.StringToBool(d.Webgui.Limitnetworks)),
		WorkerProcesses:           types.Int64Value(tools.StringToInt64(d.Http.Workerprocesses)),
		WorkerConnections:         types.Int64Value(tools.StringToInt64(d.Http.Workerconnections)),
		Sendfile:                  types.BoolValue(tools.StringToBool(d.Http.Sendfile)),
		KeepaliveTimeout:          types.Int64Value(tools.StringToInt64(d.Http.KeepaliveTimeout)),
		ResetTimedOut:             types.BoolValue(tools.StringToBool(d.Http.ResetTimedout)),
		DefaultType:               types.StringValue(d.Http.DefaultType),
		ServerNamesHashBucketSize: types.Int64Value(tools.StringToInt64(d.Http.ServerNamesHashBucketSize)),
		ServerNamesHashMaxSize:    types.Int64Value(tools.StringToInt64(d.Http.ServerNamesHashMaxSize)),
		VariablesHashMaxSize:      types.Int64Value(tools.StringToInt64(d.Http.VariablesHashMaxSize)),
		VariablesHashBucketSize:   types.Int64Value(tools.StringToInt64(d.Http.VariablesHashBucketSize)),
		AutoblockResponse:         types.StringValue(d.Http.BanResponse.String()),
		LogBannedRequests:         types.BoolValue(tools.StringToBool(d.Http.LogPermBan)),
		BotUserAgents:             tools.StringSliceToSet(d.Http.BotsUa),
		HeadersMore:               types.BoolValue(tools.StringToBool(d.Http.HeadersMoreEnable)),
		Id:                        types.StringValue(settingsID),
	}, nil
}
