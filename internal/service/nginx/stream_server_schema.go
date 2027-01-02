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

type streamServerResourceModel struct {
	ListenAddresses     types.Set    `tfsdk:"listen_addresses"`
	SyslogTargets       types.Set    `tfsdk:"syslog_targets"`
	UDP                 types.Bool   `tfsdk:"udp"`
	TrustedProxies      types.Set    `tfsdk:"trusted_proxies"`
	ProxyProtocol       types.Bool   `tfsdk:"proxy_protocol"`
	Certificate         types.String `tfsdk:"certificate"`
	ClientCACertificate types.String `tfsdk:"client_ca_certificate"`
	VerifyClient        types.String `tfsdk:"verify_client"`
	AccessLogFormat     types.String `tfsdk:"access_log_format"`
	ErrorLogLevel       types.String `tfsdk:"error_log_level"`
	RouteField          types.String `tfsdk:"route_field"`
	Upstream            types.String `tfsdk:"upstream"`
	SNIHostnameMap      types.String `tfsdk:"sni_hostname_map"`
	IPACL               types.String `tfsdk:"ip_acl"`
	ProxyResponses      types.Int64  `tfsdk:"proxy_responses"`
	ProxyConnectTimeout types.Int64  `tfsdk:"proxy_connect_timeout"`
	ProxyTimeout        types.Int64  `tfsdk:"proxy_timeout"`

	Id types.String `tfsdk:"id"`
}

func streamServerResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An nginx stream (TCP/UDP) server (Services > Nginx > Configuration > Data Streams > Stream Servers). Requires the `os-nginx` plugin.",
		Attributes: map[string]schema.Attribute{
			"listen_addresses":      optSet("Enter a list of IP addresses and ports which can be used in nginx listen directives. To listen on a port on all IPs, use for example \"22,[::]:22\"."),
			"syslog_targets":        optSet("SYSLOG targets. IDs of `opnsense_nginx_syslog_target` resources."),
			"udp":                   tools.OptBool("Listen for UDP instead of TCP.", false),
			"trusted_proxies":       optSet("Enter a list of IP addresses or CIDR networks which are allowed to override the source IP address using the specified header."),
			"proxy_protocol":        tools.OptBool("If you enable the proxy protocol, a downstream proxy can send the client IP and port before the real traffic is set.", false),
			"certificate":           optString("TLS Certificate. The `ref_id` of an `opnsense_trust_cert`.", ""),
			"client_ca_certificate": optString("CA Certificate. The `ref_id` of an `opnsense_trust_ca`.", ""),
			"verify_client":         optString("On: the certificate is requested and validated. Use this option to protect a service with TLS authentication. Off: The certificate is not requested. Choose this option for a normal website. Optional: The certificate is requested and validated if existing. Choose this option for websites, with TLS login support or mixed TLS protected API and web content. Optional, don't verify: Do accept the certificate and let the application choose what to do. Choose this option, for the same reasons as optional but in this case, the request is passed to the backend without rejecting untrusted certificates. One of `off`, `on`, `optional`, `optional_no_ca`.", "off", stringvalidator.OneOf("off", "on", "optional", "optional_no_ca")),
			"access_log_format":     optString("Access Log Format. One of `main`, `main_ext`, `anonymized`, `disabled`.", "main", stringvalidator.OneOf("main", "main_ext", "anonymized", "disabled")),
			"error_log_level":       optString("Select Error Log Level. Log levels are listed in the order of increasing verbosity. Setting a certain log level will cause all messages of the specified and more severe log levels to be logged. One of `emerg`, `alert`, `crit`, `error`, `warn`, `notice`, `info`.", "info", stringvalidator.OneOf("emerg", "alert", "crit", "error", "warn", "notice", "info")),
			"route_field":           optString("Route With. One of `upstream`, `sni_upstream_map`.", "upstream", stringvalidator.OneOf("upstream", "sni_upstream_map")),
			"upstream":              optString("Select an upstream to proxy to. ID of an `opnsense_nginx_upstream`.", ""),
			"sni_hostname_map":      optString("Select an upstream map to choose the host based on the name given by the client. UUID of an SNI hostname map.", ""),
			"ip_acl":                optString("If you select an IP ACL, the client can only access this service if it fulfills this requirement. UUID of an IP ACL.", ""),
			"proxy_responses":       optInt("Due to the nature of UDP, nginx cannot know, when the communication ends and this helps as it tells nginx the number of datagrams the communication is expected to last on server side and it is expected to be closed afterwards. If you enter 0, it is expected, that the server never responds to a datagram. If nginx gets a datagram, it will still get forwarded to the client. Setting this option might be useful in (mostly) unidirectional communication as well.", int64validator.AtLeast(0)),
			"proxy_connect_timeout": optInt("Defines a timeout (in seconds) for establishing a connection with a proxied server.", int64validator.AtLeast(0)),
			"proxy_timeout":         optInt("Sets the timeout (in seconds) between two successive read or write operations on client or proxied server connections.", int64validator.AtLeast(0)),
			"id":                    schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the stream server.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertStreamServerSchemaToStruct(d *streamServerResourceModel) (*nginx.StreamServer, error) {
	return &nginx.StreamServer{
		ListenAddress:       api.SelectedMapList(tools.SetToStringSlice(d.ListenAddresses)),
		SyslogTargets:       api.SelectedMapList(tools.SetToStringSlice(d.SyslogTargets)),
		Udp:                 tools.BoolToString(d.UDP.ValueBool()),
		TrustedProxies:      api.SelectedMapList(tools.SetToStringSlice(d.TrustedProxies)),
		ProxyProtocol:       tools.BoolToString(d.ProxyProtocol.ValueBool()),
		Certificate:         api.SelectedMap(d.Certificate.ValueString()),
		Ca:                  api.SelectedMap(d.ClientCACertificate.ValueString()),
		VerifyClient:        api.SelectedMap(d.VerifyClient.ValueString()),
		AccessLogFormat:     api.SelectedMap(d.AccessLogFormat.ValueString()),
		ErrorLogLevel:       api.SelectedMap(d.ErrorLogLevel.ValueString()),
		RouteField:          api.SelectedMap(d.RouteField.ValueString()),
		Upstream:            api.SelectedMap(d.Upstream.ValueString()),
		SniUpstreamMap:      api.SelectedMap(d.SNIHostnameMap.ValueString()),
		IpAcl:               api.SelectedMap(d.IPACL.ValueString()),
		ProxyResponses:      tools.IntOrEmpty(d.ProxyResponses),
		ProxyConnectTimeout: tools.IntOrEmpty(d.ProxyConnectTimeout),
		ProxyTimeout:        tools.IntOrEmpty(d.ProxyTimeout),
	}, nil
}

func convertStreamServerStructToSchema(d *nginx.StreamServer) (*streamServerResourceModel, error) {
	return &streamServerResourceModel{
		ListenAddresses:     tools.StringSliceToSet(d.ListenAddress),
		SyslogTargets:       tools.StringSliceToSet(d.SyslogTargets),
		UDP:                 types.BoolValue(tools.StringToBool(d.Udp)),
		TrustedProxies:      tools.StringSliceToSet(d.TrustedProxies),
		ProxyProtocol:       types.BoolValue(tools.StringToBool(d.ProxyProtocol)),
		Certificate:         types.StringValue(d.Certificate.String()),
		ClientCACertificate: types.StringValue(d.Ca.String()),
		VerifyClient:        types.StringValue(d.VerifyClient.String()),
		AccessLogFormat:     types.StringValue(d.AccessLogFormat.String()),
		ErrorLogLevel:       types.StringValue(d.ErrorLogLevel.String()),
		RouteField:          types.StringValue(d.RouteField.String()),
		Upstream:            types.StringValue(d.Upstream.String()),
		SNIHostnameMap:      types.StringValue(d.SniUpstreamMap.String()),
		IPACL:               types.StringValue(d.IpAcl.String()),
		ProxyResponses:      tools.StringToInt64Null(d.ProxyResponses),
		ProxyConnectTimeout: tools.StringToInt64Null(d.ProxyConnectTimeout),
		ProxyTimeout:        tools.StringToInt64Null(d.ProxyTimeout),
	}, nil
}
