package nginx

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type locationResourceModel struct {
	Description             types.String `tfsdk:"description"`
	URLPattern              types.String `tfsdk:"url_pattern"`
	MatchType               types.String `tfsdk:"match_type"`
	SecurityRules           types.Bool   `tfsdk:"security_rules"`
	LearningMode            types.Bool   `tfsdk:"learning_mode"`
	SecurityRulesErrorPage  types.String `tfsdk:"security_rules_error_page"`
	XssBlockScore           types.Int64  `tfsdk:"xss_block_score"`
	SqliBlockScore          types.Int64  `tfsdk:"sqli_block_score"`
	CustomPolicies          types.Set    `tfsdk:"custom_policies"`
	Upstream                types.String `tfsdk:"upstream"`
	PathPrefix              types.String `tfsdk:"path_prefix"`
	CachePath               types.String `tfsdk:"cache_path"`
	CacheUseStale           types.Set    `tfsdk:"cache_use_stale"`
	CacheMethods            types.Set    `tfsdk:"cache_methods"`
	CacheMinUses            types.Int64  `tfsdk:"cache_min_uses"`
	CacheValid              types.Int64  `tfsdk:"cache_valid"`
	ProxyCacheValid         types.Set    `tfsdk:"proxy_cache_valid"`
	CacheBackgroundUpdate   types.Bool   `tfsdk:"cache_background_update"`
	CacheLock               types.Bool   `tfsdk:"cache_lock"`
	CacheRevalidate         types.Bool   `tfsdk:"cache_revalidate"`
	Root                    types.String `tfsdk:"root"`
	Rewrites                types.Set    `tfsdk:"rewrites"`
	Index                   types.Set    `tfsdk:"index"`
	Autoindex               types.Bool   `tfsdk:"autoindex"`
	BasicAuthRealm          types.String `tfsdk:"basic_auth_realm"`
	BasicAuthUserList       types.String `tfsdk:"basic_auth_user_list"`
	AdvancedACL             types.Bool   `tfsdk:"advanced_acl"`
	ForceHttps              types.Bool   `tfsdk:"force_https"`
	PHP                     types.Bool   `tfsdk:"php"`
	PHPOverrideScriptname   types.String `tfsdk:"php_override_scriptname"`
	LimitRequestConnections types.Set    `tfsdk:"limit_request_connections"`
	MaxBodySize             types.String `tfsdk:"max_body_size"`
	BodyBufferSize          types.String `tfsdk:"body_buffer_size"`
	Honeypot                types.Bool   `tfsdk:"honeypot"`
	Websocket               types.Bool   `tfsdk:"websocket"`
	UpstreamKeepalive       types.Bool   `tfsdk:"upstream_keepalive"`
	ProxyBufferSize         types.Int64  `tfsdk:"proxy_buffer_size"`
	ProxyBuffersCount       types.Int64  `tfsdk:"proxy_buffers_count"`
	ProxyBuffersSize        types.Int64  `tfsdk:"proxy_buffers_size"`
	ProxyBusyBuffersSize    types.Int64  `tfsdk:"proxy_busy_buffers_size"`
	ProxyIgnoreClientAbort  types.Bool   `tfsdk:"proxy_ignore_client_abort"`
	ProxyRequestBuffering   types.Bool   `tfsdk:"proxy_request_buffering"`
	ProxyBuffering          types.Bool   `tfsdk:"proxy_buffering"`
	ProxyReadTimeout        types.Int64  `tfsdk:"proxy_read_timeout"`
	ProxySendTimeout        types.Int64  `tfsdk:"proxy_send_timeout"`
	IPACL                   types.String `tfsdk:"ip_acl"`
	Satisfy                 types.String `tfsdk:"satisfy"`
	ProxyMaxTempFileSize    types.Int64  `tfsdk:"proxy_max_temp_file_size"`
	ProxySslServerName      types.Bool   `tfsdk:"proxy_ssl_server_name"`
	ErrorPages              types.Set    `tfsdk:"error_pages"`
	ProxyInterceptErrors    types.String `tfsdk:"proxy_intercept_errors"`

	Id types.String `tfsdk:"id"`
}

func locationResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An nginx location: how requests matching a URL pattern are served (Services > Nginx > Configuration > HTTP(S) > Location). Requires the `os-nginx` plugin.",
		Attributes: map[string]schema.Attribute{
			"description":               schema.StringAttribute{MarkdownDescription: "Description of the location.", Required: true},
			"url_pattern":               schema.StringAttribute{MarkdownDescription: "The URL pattern to match.", Required: true},
			"match_type":                optString("Choose how to match on \"URL Pattern\". `\"\"` is a prefix match. One of `\"\"`, `=`, `~`, `~*`, `^~`.", "", stringvalidator.OneOf("", "=", "~", "~*", "^~")),
			"security_rules":            tools.OptBool("Enable WAF.", false),
			"learning_mode":             tools.OptBool("Enable learning mode means nothing is blocked but logged.", false),
			"security_rules_error_page": optString("Select a custom error page to display instead of the default builtin error pages for security rule violations. Only the page content itself is used. Status code rewriting and redirection is not supported. ID of an `opnsense_nginx_error_page`.", ""),
			"xss_block_score":           optInt("Block XSS with a score above the specified value using generic detection."),
			"sqli_block_score":          optInt("Block SQL injection with a score above the specified value using generic detection."),
			"custom_policies":           optSet("Select custom security policies. UUIDs of Naxsi custom policy entries."),
			"upstream":                  optString("Select an upstream to proxy to or connect via FastCGI if chosen. ID of an `opnsense_nginx_upstream`.", ""),
			"path_prefix":               optString("Define an optional path prefix for this location. It will be prepended to the path so http://www.example.com/index.php will be sent to http://www.example.com/app/index.php on your upstream if you choose \"/app\" as path prefix.", ""),
			"cache_path":                optString("Choose a cache directory if you want to cache responses. ID of an `opnsense_nginx_cache_path`.", ""),
			"cache_use_stale":           optSetV("If you enable this option, a stale response will be sent when in cases the original server is unable to (for example if it is down). One of `error`, `timeout`, `invalid_header`, `updating`, `http_403`, `http_404`, `http_429`, `http_500`, `http_502`, `http_503`, `http_504`.", []string{}, setvalidator.ValueStringsAre(stringvalidator.OneOf("error", "timeout", "invalid_header", "updating", "http_403", "http_404", "http_429", "http_500", "http_502", "http_503", "http_504"))),
			"cache_methods":             optSetV("Select the HTTP verbs to cache. GET and HEAD will be always cached. One of `POST`.", []string{}, setvalidator.ValueStringsAre(stringvalidator.OneOf("POST"))),
			"cache_min_uses":            optIntDefault("Enter how often the resource must be hit before adding it to the cache.", 1),
			"cache_valid":               optInt("Force caching of 200, 301 and 302 responses according to the request methods enabled for caching. Given in minutes; leave empty to rely on request/response headers from client and upstream."),
			"proxy_cache_valid":         optSet("Force caching of response codes specified at Response Code Caching page. UUIDs of response code caching rule entries."),
			"cache_background_update":   tools.OptBool("Return a stale response to the client and update the cache.", false),
			"cache_lock":                tools.OptBool("Only allow a single request to call the backend on the same URL at a single time.", false),
			"cache_revalidate":          tools.OptBool("Only request a new version, if the content has changed since the last cache update.", false),
			"root":                      optString("Enter the file system root from which the files are served.", ""),
			"rewrites":                  optSet("Choose URL rewriting rules. UUIDs of URL rewrite entries."),
			"index":                     optSet("Enter a list of file extensions, which are served instead of a directory. It is common to use index.html or index.php here."),
			"autoindex":                 tools.OptBool("Check this to serve a file list when a directory is requested. This is useful for serving multiple files with someone without a web application. It is recommended to use this option only with authentication.", false),
			"basic_auth_realm":          optString("Enter the realm for this directory and enable authentication.", ""),
			"basic_auth_user_list":      optString("Select a credential list to use. ID of an `opnsense_nginx_user_list`.", ""),
			"advanced_acl":              tools.OptBool("Send an authentication request to the OPNsense backend for advanced access control.", false),
			"force_https":               tools.OptBool("If the request scheme is not HTTPS, redirect to use HTTPS for this location.", false),
			"php":                       tools.OptBool("Only use this setting if you know what you are doing. If not, expect your machine to get compromised. Use this setting when you want to run a local PHP application or call an external upstream, if selected, via FastCGI. Example upstreams are PHP-FPM or Rails via FastCGI API.", false),
			"php_override_scriptname":   optString("If you set this setting, all requests are sent to this script instead of the request path (URL). Not using this setting on a remote instance can be dangerous.", ""),
			"limit_request_connections": optSet("If you choose multiple limits, the strictest will be used. UUIDs of request/connection limit entries."),
			"max_body_size":             optString("If the request is larger, it will be rejected with error 413 (Request Entity Too Large). For example, you can enter 200m.", ""),
			"body_buffer_size":          optString("If the request exceeds this size, it will be written to disk. Enter a number and a unit like 1m.", ""),
			"honeypot":                  tools.OptBool("If you enable the honeypot, all requests to this location will go to a special temporary log which will be used to block the IP. This is dangerous because you may accidentally block legitimate users or search engines. The result is available as a special alias in the firewall section. For example you can trigger on locations of Wordpress for phpMyAdmin if you are not using it.", false),
			"websocket":                 tools.OptBool("If you enable the WebSocket Support option, nginx will pass the upgrade header to the backed server. Mutually exclusive with Keepalive support.", false),
			"upstream_keepalive":        tools.OptBool("Adds the directives required for upstream keepalive to work (enables HTTP 1.1 and clears the Connection header). Mutually exclusive with WebSocket support. Keepalive parameters must be set in Upstream settings too.", false),
			"proxy_buffer_size":         optInt("Proxy buffer size in kilobytes. By default this is the size of one page (4 or 8 Kilobytes). It can be changed."),
			"proxy_buffers_count":       optInt("Count of buffers for a single connection."),
			"proxy_buffers_size":        optInt("Size of buffers of a single connection, in kilobytes."),
			"proxy_busy_buffers_size":   optInt("When this buffer size (in kilobytes) is reached, nginx will send a part of the response to the client."),
			"proxy_ignore_client_abort": tools.OptBool("If you enable this option, nginx will not terminate the connection to the backend server if the client connection is terminated.", false),
			"proxy_request_buffering":   tools.OptBool("If you enable the Request Buffering option, nginx will read the whole request body from the client before sending it to the backend server.", true),
			"proxy_buffering":           tools.OptBool("If you enable the Response Buffering option, nginx will buffer response from the backed server.", true),
			"proxy_read_timeout":        optInt("Enter a custom timeout between data received from the client after which the connection is closed."),
			"proxy_send_timeout":        optInt("Enter a custom timeout between data it sent to the client after which the connection is closed."),
			"ip_acl":                    optString("If you select an IP ACL, the client can only access this service if it fulfills this requirement. UUID of an IP ACL.", ""),
			"satisfy":                   optString("All: All access restrictions must be fulfilled; Any: Any of the access restrictions must be fulfilled. One of `\"\"`, `any`, `all`.", "", stringvalidator.OneOf("", "any", "all")),
			"proxy_max_temp_file_size":  optInt("The maximum temporary file size limit. This does not apply to cached requests and responses.", int64validator.AtLeast(0)),
			"proxy_ssl_server_name":     tools.OptBool("Check this box, if you want to passthrough the hostname you get from the downstream to the upstream connection. Can be overriden in the upstream's hostname configuration. Please note, that TLS server certificates are validated against this servername. If the server name passed by the client leads to different processing on the upstream server (i.e. different virtual host is choosen), this may cause security leaks.", false),
			"error_pages":               optSet("Select custom error pages to display instead of the default builtin error pages. Selection will override error pages configured on HTTP server. IDs of `opnsense_nginx_error_page` resources."),
			"proxy_intercept_errors":    optString("Intercept responses with codes greater than or equal to 300 and redirect to processing with custom error pages. One of `Inherit`, `on`, `off`.", "Inherit", stringvalidator.OneOf("Inherit", "on", "off")),
			"id":                        schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the location.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertLocationSchemaToStruct(d *locationResourceModel) (*nginx.Location, error) {
	return &nginx.Location{
		Description:             d.Description.ValueString(),
		Urlpattern:              d.URLPattern.ValueString(),
		Matchtype:               api.SelectedMap(d.MatchType.ValueString()),
		EnableSecrules:          tools.BoolToString(d.SecurityRules.ValueBool()),
		EnableLearningMode:      tools.BoolToString(d.LearningMode.ValueBool()),
		SecrulesErrorpage:       api.SelectedMap(d.SecurityRulesErrorPage.ValueString()),
		XssBlockScore:           tools.IntOrEmpty(d.XssBlockScore),
		SqliBlockScore:          tools.IntOrEmpty(d.SqliBlockScore),
		CustomPolicy:            api.SelectedMapList(tools.SetToStringSlice(d.CustomPolicies)),
		Upstream:                api.SelectedMap(d.Upstream.ValueString()),
		PathPrefix:              d.PathPrefix.ValueString(),
		CachePath:               api.SelectedMap(d.CachePath.ValueString()),
		CacheUseStale:           api.SelectedMapList(tools.SetToStringSlice(d.CacheUseStale)),
		CacheMethods:            api.SelectedMapList(tools.SetToStringSlice(d.CacheMethods)),
		CacheMinUses:            tools.Int64ToString(d.CacheMinUses.ValueInt64()),
		CacheValid:              tools.IntOrEmpty(d.CacheValid),
		ProxyCacheValid:         api.SelectedMapList(tools.SetToStringSlice(d.ProxyCacheValid)),
		CacheBackgroundUpdate:   tools.BoolToString(d.CacheBackgroundUpdate.ValueBool()),
		CacheLock:               tools.BoolToString(d.CacheLock.ValueBool()),
		CacheRevalidate:         tools.BoolToString(d.CacheRevalidate.ValueBool()),
		Root:                    d.Root.ValueString(),
		Rewrites:                api.SelectedMapList(tools.SetToStringSlice(d.Rewrites)),
		Index:                   api.SelectedMapList(tools.SetToStringSlice(d.Index)),
		Autoindex:               tools.BoolToString(d.Autoindex.ValueBool()),
		Authbasic:               d.BasicAuthRealm.ValueString(),
		Authbasicuserfile:       api.SelectedMap(d.BasicAuthUserList.ValueString()),
		AdvancedAcl:             tools.BoolToString(d.AdvancedACL.ValueBool()),
		ForceHttps:              tools.BoolToString(d.ForceHttps.ValueBool()),
		PhpEnable:               tools.BoolToString(d.PHP.ValueBool()),
		PhpOverrideScriptname:   d.PHPOverrideScriptname.ValueString(),
		LimitRequestConnections: api.SelectedMapList(tools.SetToStringSlice(d.LimitRequestConnections)),
		MaxBodySize:             d.MaxBodySize.ValueString(),
		BodyBufferSize:          d.BodyBufferSize.ValueString(),
		Honeypot:                tools.BoolToString(d.Honeypot.ValueBool()),
		Websocket:               tools.BoolToString(d.Websocket.ValueBool()),
		UpstreamKeepalive:       tools.BoolToString(d.UpstreamKeepalive.ValueBool()),
		ProxyBufferSize:         tools.IntOrEmpty(d.ProxyBufferSize),
		ProxyBuffersCount:       tools.IntOrEmpty(d.ProxyBuffersCount),
		ProxyBuffersSize:        tools.IntOrEmpty(d.ProxyBuffersSize),
		ProxyBusyBuffersSize:    tools.IntOrEmpty(d.ProxyBusyBuffersSize),
		ProxyIgnoreClientAbort:  tools.BoolToString(d.ProxyIgnoreClientAbort.ValueBool()),
		ProxyRequestBuffering:   tools.BoolToString(d.ProxyRequestBuffering.ValueBool()),
		ProxyBuffering:          tools.BoolToString(d.ProxyBuffering.ValueBool()),
		ProxyReadTimeout:        tools.IntOrEmpty(d.ProxyReadTimeout),
		ProxySendTimeout:        tools.IntOrEmpty(d.ProxySendTimeout),
		IpAcl:                   api.SelectedMap(d.IPACL.ValueString()),
		Satisfy:                 api.SelectedMap(d.Satisfy.ValueString()),
		ProxyMaxTempFileSize:    tools.IntOrEmpty(d.ProxyMaxTempFileSize),
		ProxySslServerName:      tools.BoolToString(d.ProxySslServerName.ValueBool()),
		Errorpages:              api.SelectedMapList(tools.SetToStringSlice(d.ErrorPages)),
		ProxyInterceptErrors:    api.SelectedMap(d.ProxyInterceptErrors.ValueString()),
	}, nil
}

func convertLocationStructToSchema(d *nginx.Location) (*locationResourceModel, error) {
	return &locationResourceModel{
		Description:             types.StringValue(d.Description),
		URLPattern:              types.StringValue(d.Urlpattern),
		MatchType:               types.StringValue(d.Matchtype.String()),
		SecurityRules:           types.BoolValue(tools.StringToBool(d.EnableSecrules)),
		LearningMode:            types.BoolValue(tools.StringToBool(d.EnableLearningMode)),
		SecurityRulesErrorPage:  types.StringValue(d.SecrulesErrorpage.String()),
		XssBlockScore:           tools.StringToInt64Null(d.XssBlockScore),
		SqliBlockScore:          tools.StringToInt64Null(d.SqliBlockScore),
		CustomPolicies:          tools.StringSliceToSet(d.CustomPolicy),
		Upstream:                types.StringValue(d.Upstream.String()),
		PathPrefix:              types.StringValue(d.PathPrefix),
		CachePath:               types.StringValue(d.CachePath.String()),
		CacheUseStale:           tools.StringSliceToSet(d.CacheUseStale),
		CacheMethods:            tools.StringSliceToSet(d.CacheMethods),
		CacheMinUses:            types.Int64Value(tools.StringToInt64(d.CacheMinUses)),
		CacheValid:              tools.StringToInt64Null(d.CacheValid),
		ProxyCacheValid:         tools.StringSliceToSet(d.ProxyCacheValid),
		CacheBackgroundUpdate:   types.BoolValue(tools.StringToBool(d.CacheBackgroundUpdate)),
		CacheLock:               types.BoolValue(tools.StringToBool(d.CacheLock)),
		CacheRevalidate:         types.BoolValue(tools.StringToBool(d.CacheRevalidate)),
		Root:                    types.StringValue(d.Root),
		Rewrites:                tools.StringSliceToSet(d.Rewrites),
		Index:                   tools.StringSliceToSet(d.Index),
		Autoindex:               types.BoolValue(tools.StringToBool(d.Autoindex)),
		BasicAuthRealm:          types.StringValue(d.Authbasic),
		BasicAuthUserList:       types.StringValue(d.Authbasicuserfile.String()),
		AdvancedACL:             types.BoolValue(tools.StringToBool(d.AdvancedAcl)),
		ForceHttps:              types.BoolValue(tools.StringToBool(d.ForceHttps)),
		PHP:                     types.BoolValue(tools.StringToBool(d.PhpEnable)),
		PHPOverrideScriptname:   types.StringValue(d.PhpOverrideScriptname),
		LimitRequestConnections: tools.StringSliceToSet(d.LimitRequestConnections),
		MaxBodySize:             types.StringValue(d.MaxBodySize),
		BodyBufferSize:          types.StringValue(d.BodyBufferSize),
		Honeypot:                types.BoolValue(tools.StringToBool(d.Honeypot)),
		Websocket:               types.BoolValue(tools.StringToBool(d.Websocket)),
		UpstreamKeepalive:       types.BoolValue(tools.StringToBool(d.UpstreamKeepalive)),
		ProxyBufferSize:         tools.StringToInt64Null(d.ProxyBufferSize),
		ProxyBuffersCount:       tools.StringToInt64Null(d.ProxyBuffersCount),
		ProxyBuffersSize:        tools.StringToInt64Null(d.ProxyBuffersSize),
		ProxyBusyBuffersSize:    tools.StringToInt64Null(d.ProxyBusyBuffersSize),
		ProxyIgnoreClientAbort:  types.BoolValue(tools.StringToBool(d.ProxyIgnoreClientAbort)),
		ProxyRequestBuffering:   types.BoolValue(tools.StringToBool(d.ProxyRequestBuffering)),
		ProxyBuffering:          types.BoolValue(tools.StringToBool(d.ProxyBuffering)),
		ProxyReadTimeout:        tools.StringToInt64Null(d.ProxyReadTimeout),
		ProxySendTimeout:        tools.StringToInt64Null(d.ProxySendTimeout),
		IPACL:                   types.StringValue(d.IpAcl.String()),
		Satisfy:                 types.StringValue(d.Satisfy.String()),
		ProxyMaxTempFileSize:    tools.StringToInt64Null(d.ProxyMaxTempFileSize),
		ProxySslServerName:      types.BoolValue(tools.StringToBool(d.ProxySslServerName)),
		ErrorPages:              tools.StringSliceToSet(d.Errorpages),
		ProxyInterceptErrors:    types.StringValue(d.ProxyInterceptErrors.String()),
	}, nil
}
