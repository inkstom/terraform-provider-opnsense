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

type upstreamResourceModel struct {
	Description            types.String `tfsdk:"description"`
	Servers                types.Set    `tfsdk:"servers"`
	LoadBalancing          types.String `tfsdk:"load_balancing"`
	Keepalive              types.Int64  `tfsdk:"keepalive"`
	KeepaliveRequests      types.Int64  `tfsdk:"keepalive_requests"`
	KeepaliveTimeout       types.Int64  `tfsdk:"keepalive_timeout"`
	HostPort               types.Int64  `tfsdk:"host_port"`
	XForwardedHostVerbatim types.Bool   `tfsdk:"x_forwarded_host_verbatim"`
	ProxyProtocol          types.Bool   `tfsdk:"proxy_protocol"`
	Store                  types.Bool   `tfsdk:"store"`
	TLSEnabled             types.Bool   `tfsdk:"tls_enabled"`
	TLSClientCertificate   types.String `tfsdk:"tls_client_certificate"`
	TLSNameOverride        types.String `tfsdk:"tls_name_override"`
	TLSProtocolVersions    types.Set    `tfsdk:"tls_protocol_versions"`
	TLSSessionReuse        types.Bool   `tfsdk:"tls_session_reuse"`
	TLSTrustedCertificates types.Set    `tfsdk:"tls_trusted_certificates"`
	TLSVerify              types.Bool   `tfsdk:"tls_verify"`
	TLSVerifyDepth         types.Int64  `tfsdk:"tls_verify_depth"`

	Id types.String `tfsdk:"id"`
}

func upstreamResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An nginx upstream: a load-balanced group of upstream servers (Services > Nginx > Configuration > Upstream > Upstream). Requires the `os-nginx` plugin.",
		Attributes: map[string]schema.Attribute{
			"description":               schema.StringAttribute{MarkdownDescription: "Description of the upstream.", Required: true},
			"servers":                   schema.SetAttribute{MarkdownDescription: "The servers of this upstream. IDs of `opnsense_nginx_upstream_server` resources.", ElementType: types.StringType, Required: true},
			"load_balancing":            optString("Load balancing algorithm. `\"\"` means weighted round robin. One of `\"\"`, `ip_hash`.", "", stringvalidator.OneOf("", "ip_hash")),
			"keepalive":                 optInt("Activates the connections cache for upstream server and sets the max number of idle connections that are preserved in the cache of each worker process. Leave blank or set to 0 to disable. Keepalive support should be enabled at Location settings also.", int64validator.AtLeast(0)),
			"keepalive_requests":        optInt("Sets the maximum number of requests that can be served through one keepalive connection. NGINX default is 1000.", int64validator.AtLeast(1)),
			"keepalive_timeout":         optInt("Sets a timeout in seconds during which an idle keepalive connection to an upstream server will stay open. NGINX default is 75s.", int64validator.AtLeast(1)),
			"host_port":                 optInt("Add this port value to the Host header. Not used by default.", int64validator.AtLeast(1)),
			"x_forwarded_host_verbatim": tools.OptBool("Use Host header value from the client request ($http_host) for X-Forwarded-Host header. $host variable is used by default. Enabling this may cause incorrect behavior in case of malicious requests such as incorrect hostnames being logged or invalid redirects being performed.", false),
			"proxy_protocol":            tools.OptBool("If you enable the proxy protocol, an upstream proxy or server will get the client IP and the server port before the real traffic is sent.", false),
			"store":                     tools.OptBool("Store the response on the local storage.", false),
			"tls_enabled":               tools.OptBool("Use TLS (HTTPS) to connect to the server.", false),
			"tls_client_certificate":    optString("Authenticate on the Server using a client certificate. The `ref_id` of an `opnsense_trust_cert`.", ""),
			"tls_name_override":         optString("Force a specific hostname for the backend connection instead of passing the hostname from the downstream connection to the upstream connection.", ""),
			"tls_protocol_versions":     optSetV("TLS versions used to connect to the servers. Empty uses the nginx default. One of `TLSv1`, `TLSv1.1`, `TLSv1.2`, `TLSv1.3`.", []string{}, setvalidator.ValueStringsAre(stringvalidator.OneOf("TLSv1", "TLSv1.1", "TLSv1.2", "TLSv1.3"))),
			"tls_session_reuse":         tools.OptBool("Reuse TLS sessions when connecting to the servers.", true),
			"tls_trusted_certificates":  optSet("CAs trusted to sign the server certificates. The `ref_id` of `opnsense_trust_ca` resources."),
			"tls_verify":                tools.OptBool("Don't turn it off unless you really know what you are doing! Never do it because a random website tells you to do.", true),
			"tls_verify_depth":          optInt("Choose how many sub-CAs can be between the server certificate and a trusted CA. 1 means the certificate has to be signed directly by a CA.", int64validator.AtLeast(1)),
			"id":                        schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the upstream.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertUpstreamSchemaToStruct(d *upstreamResourceModel) (*nginx.Upstream, error) {
	return &nginx.Upstream{
		Description:            d.Description.ValueString(),
		Serverentries:          api.SelectedMapList(tools.SetToStringSlice(d.Servers)),
		LoadBalancingAlgorithm: api.SelectedMap(d.LoadBalancing.ValueString()),
		Keepalive:              tools.IntOrEmpty(d.Keepalive),
		KeepaliveRequests:      tools.IntOrEmpty(d.KeepaliveRequests),
		KeepaliveTimeout:       tools.IntOrEmpty(d.KeepaliveTimeout),
		HostPort:               tools.IntOrEmpty(d.HostPort),
		XForwardedHostVerbatim: tools.BoolToString(d.XForwardedHostVerbatim.ValueBool()),
		ProxyProtocol:          tools.BoolToString(d.ProxyProtocol.ValueBool()),
		Store:                  tools.BoolToString(d.Store.ValueBool()),
		TlsEnable:              tools.BoolToString(d.TLSEnabled.ValueBool()),
		TlsClientCertificate:   api.SelectedMap(d.TLSClientCertificate.ValueString()),
		TlsNameOverride:        d.TLSNameOverride.ValueString(),
		TlsProtocolVersions:    api.SelectedMapList(tools.SetToStringSlice(d.TLSProtocolVersions)),
		TlsSessionReuse:        tools.BoolToString(d.TLSSessionReuse.ValueBool()),
		TlsTrustedCertificate:  api.SelectedMapList(tools.SetToStringSlice(d.TLSTrustedCertificates)),
		TlsVerify:              tools.BoolToString(d.TLSVerify.ValueBool()),
		TlsVerifyDepth:         tools.IntOrEmpty(d.TLSVerifyDepth),
	}, nil
}

func convertUpstreamStructToSchema(d *nginx.Upstream) (*upstreamResourceModel, error) {
	return &upstreamResourceModel{
		Description:            types.StringValue(d.Description),
		Servers:                tools.StringSliceToSet(d.Serverentries),
		LoadBalancing:          types.StringValue(d.LoadBalancingAlgorithm.String()),
		Keepalive:              tools.StringToInt64Null(d.Keepalive),
		KeepaliveRequests:      tools.StringToInt64Null(d.KeepaliveRequests),
		KeepaliveTimeout:       tools.StringToInt64Null(d.KeepaliveTimeout),
		HostPort:               tools.StringToInt64Null(d.HostPort),
		XForwardedHostVerbatim: types.BoolValue(tools.StringToBool(d.XForwardedHostVerbatim)),
		ProxyProtocol:          types.BoolValue(tools.StringToBool(d.ProxyProtocol)),
		Store:                  types.BoolValue(tools.StringToBool(d.Store)),
		TLSEnabled:             types.BoolValue(tools.StringToBool(d.TlsEnable)),
		TLSClientCertificate:   types.StringValue(d.TlsClientCertificate.String()),
		TLSNameOverride:        types.StringValue(d.TlsNameOverride),
		TLSProtocolVersions:    tools.StringSliceToSet(d.TlsProtocolVersions),
		TLSSessionReuse:        types.BoolValue(tools.StringToBool(d.TlsSessionReuse)),
		TLSTrustedCertificates: tools.StringSliceToSet(d.TlsTrustedCertificate),
		TLSVerify:              types.BoolValue(tools.StringToBool(d.TlsVerify)),
		TLSVerifyDepth:         tools.StringToInt64Null(d.TlsVerifyDepth),
	}, nil
}
