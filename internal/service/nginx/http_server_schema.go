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

type httpServerResourceModel struct {
	ServerNames                    types.Set    `tfsdk:"server_names"`
	SyslogTargets                  types.Set    `tfsdk:"syslog_targets"`
	ListenHTTPAddresses            types.Set    `tfsdk:"listen_http_addresses"`
	ListenHttpsAddresses           types.Set    `tfsdk:"listen_https_addresses"`
	DefaultServer                  types.Bool   `tfsdk:"default_server"`
	TLSRejectHandshake             types.Bool   `tfsdk:"tls_reject_handshake"`
	ProxyProtocol                  types.Bool   `tfsdk:"proxy_protocol"`
	TrustedProxies                 types.Set    `tfsdk:"trusted_proxies"`
	TrustedProxiesAlias            types.String `tfsdk:"trusted_proxies_alias"`
	RealIPSource                   types.String `tfsdk:"real_ip_source"`
	Locations                      types.Set    `tfsdk:"locations"`
	Rewrites                       types.Set    `tfsdk:"rewrites"`
	Root                           types.String `tfsdk:"root"`
	Certificate                    types.String `tfsdk:"certificate"`
	ClientCACertificates           types.Set    `tfsdk:"client_ca_certificates"`
	VerifyClient                   types.String `tfsdk:"verify_client"`
	AccessLogFormat                types.String `tfsdk:"access_log_format"`
	ErrorLogLevel                  types.String `tfsdk:"error_log_level"`
	LogHandshakes                  types.Bool   `tfsdk:"log_handshakes"`
	AcmeSupport                    types.Bool   `tfsdk:"acme_support"`
	Charset                        types.String `tfsdk:"charset"`
	HttpsOnly                      types.Bool   `tfsdk:"https_only"`
	HTTP2                          types.Bool   `tfsdk:"http2"`
	HTTP3                          types.Bool   `tfsdk:"http3"`
	TLSProtocols                   types.Set    `tfsdk:"tls_protocols"`
	TLSCiphers                     types.String `tfsdk:"tls_ciphers"`
	TLSECDHCurve                   types.String `tfsdk:"tls_ecdh_curve"`
	TLSPreferServerCiphers         types.Bool   `tfsdk:"tls_prefer_server_ciphers"`
	Resolver                       types.String `tfsdk:"resolver"`
	OCSPStapling                   types.Bool   `tfsdk:"ocsp_stapling"`
	OCSPVerify                     types.Bool   `tfsdk:"ocsp_verify"`
	BlockNonpublicData             types.Bool   `tfsdk:"block_nonpublic_data"`
	BotProtection                  types.Bool   `tfsdk:"bot_protection"`
	Gzip                           types.Bool   `tfsdk:"gzip"`
	NaxsiWhitelistSrcip            types.Set    `tfsdk:"naxsi_whitelist_srcip"`
	NaxsiExtensiveLog              types.Bool   `tfsdk:"naxsi_extensive_log"`
	Sendfile                       types.Bool   `tfsdk:"sendfile"`
	ClientHeaderBufferSize         types.Int64  `tfsdk:"client_header_buffer_size"`
	LargeClientHeaderBuffersNumber types.Int64  `tfsdk:"large_client_header_buffers_number"`
	LargeClientHeaderBuffersSize   types.Int64  `tfsdk:"large_client_header_buffers_size"`
	SecurityHeader                 types.String `tfsdk:"security_header"`
	LimitRequestConnections        types.Set    `tfsdk:"limit_request_connections"`
	MaxBodySize                    types.String `tfsdk:"max_body_size"`
	BodyBufferSize                 types.String `tfsdk:"body_buffer_size"`
	IPACL                          types.String `tfsdk:"ip_acl"`
	AdvancedACLServer              types.String `tfsdk:"advanced_acl_server"`
	Satisfy                        types.String `tfsdk:"satisfy"`
	ZeroRTT                        types.Bool   `tfsdk:"zero_rtt"`
	ErrorPages                     types.Set    `tfsdk:"error_pages"`
	ProxyInterceptErrors           types.Bool   `tfsdk:"proxy_intercept_errors"`

	Id types.String `tfsdk:"id"`
}

func httpServerResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An nginx HTTP(S) server (virtual host) (Services > Nginx > Configuration > HTTP(S) > HTTP Server). Requires the `os-nginx` plugin.",
		Attributes: map[string]schema.Attribute{
			"server_names":                       schema.SetAttribute{MarkdownDescription: "Host names this server answers to.", ElementType: types.StringType, Required: true},
			"syslog_targets":                     optSet("SYSLOG targets. IDs of `opnsense_nginx_syslog_target` resources."),
			"listen_http_addresses":              optSet("Enter a list of IP addresses and ports which can be used in nginx listen directives. To listen on a port on all IPs, use for example \"80,[::]:80\"."),
			"listen_https_addresses":             optSet("Enter a list of IP addresses and ports which can be used in nginx listen directives. To listen on a port on all IPs, use for example \"443,[::]:443\"."),
			"default_server":                     tools.OptBool("Make this server the default server of its listen addresses.", false),
			"tls_reject_handshake":               tools.OptBool("If enabled, TLS handshakes for this server will be rejected.", false),
			"proxy_protocol":                     tools.OptBool("If you enable the proxy protocol, a downstream proxy can send the client IP and port before the real traffic is set.", false),
			"trusted_proxies":                    optSet("Enter a list of IP addresses or CIDR networks which are allowed to override the source IP address using the specified header."),
			"trusted_proxies_alias":              optString("Choose a Firewall Alias for trusted proxies. The `id` of an `opnsense_firewall_alias`.", ""),
			"real_ip_source":                     optString("X-Real-IP and X-Forwarded-For are HTTP headers, while PROXY protocol is a protocol which needs to be enabled. One of `\"\"`, `X-Real-IP`, `X-Forwarded-For`, `proxy_protocol`, `CF-Connecting-IP`.", "", stringvalidator.OneOf("", "X-Real-IP", "X-Forwarded-For", "proxy_protocol", "CF-Connecting-IP")),
			"locations":                          optSet("Locations. IDs of `opnsense_nginx_location` resources."),
			"rewrites":                           optSet("Choose URL rewriting rules. UUIDs of URL rewrite entries."),
			"root":                               optString("File System Root.", ""),
			"certificate":                        optString("TLS Certificate. The `ref_id` of an `opnsense_trust_cert`.", ""),
			"client_ca_certificates":             optSet("Trusted CA certificates. The `ref_id` of `opnsense_trust_ca` resources."),
			"verify_client":                      optString("On: the certificate is requested and validated. Use this option to protect a service with TLS authentication. Off: The certificate is not requested. Choose this option for a normal website. Optional: The certificate is requested and validated if existing. Choose this option for websites, with TLS login support or mixed TLS protected API and web content. Optional, don't verify: Do accept the certificate and let the application choose what to do. Choose this option, for the same reasons as optional but in this case, the request is passed to the backend without rejecting untrusted certificates. One of `off`, `on`, `optional`, `optional_no_ca`.", "off", stringvalidator.OneOf("off", "on", "optional", "optional_no_ca")),
			"access_log_format":                  optString("Access Log Format. One of `main`, `main_ext`, `anonymized`, `disabled`.", "main", stringvalidator.OneOf("main", "main_ext", "anonymized", "disabled")),
			"error_log_level":                    optString("Select Error Log Level. Log levels are listed in the order of increasing verbosity. Setting a certain log level will cause all messages of the specified and more severe log levels to be logged. One of `emerg`, `alert`, `crit`, `error`, `warn`, `notice`, `info`.", "error", stringvalidator.OneOf("emerg", "alert", "crit", "error", "warn", "notice", "info")),
			"log_handshakes":                     tools.OptBool("Log TLS handshakes to fill the User Agent fingerprint database and detect MITM attacks.", true),
			"acme_support":                       tools.OptBool("Let the os-acme-client plugin answer HTTP-01 challenges on this server.", true),
			"charset":                            optString("Charset. One of `\"\"`, `utf-8`.", "", stringvalidator.OneOf("", "utf-8")),
			"https_only":                         tools.OptBool("If the request scheme is not HTTPS, redirect to use HTTPS for this server.", false),
			"http2":                              tools.OptBool("Enable the HTTP/2 protocol.", true),
			"http3":                              tools.OptBool("Enable HTTP/3/QUIC for this server (adds QUIC listeners and Alt-Svc header).", false),
			"tls_protocols":                      optSetV("Enable specified protocols. Default: TLSv1.2 TLSv1.3. TLSv1 and TLSv1.1 are insecure and excluded from GUI. One of `TLSv1.2`, `TLSv1.3`.", []string{"TLSv1.2", "TLSv1.3"}, setvalidator.ValueStringsAre(stringvalidator.OneOf("TLSv1.2", "TLSv1.3"))),
			"tls_ciphers":                        optString("Specify enabled ciphers in the TLS library cipher string format. Example: ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256. NGINX default (empty field): HIGH:!aNULL:!MD5.", ""),
			"tls_ecdh_curve":                     optString("Specify a curve(s) for ECDHE ciphers. NGINX default (empty field): auto.", ""),
			"tls_prefer_server_ciphers":          tools.OptBool("Prefers server ciphers over client ciphers.", true),
			"resolver":                           optString("Specify resolver for Upstream names resolution, OCSP stapling etc. Uses system resolver if not specified but can produce warning messages in log. UUID of a resolver.", ""),
			"ocsp_stapling":                      tools.OptBool("If you check this box, OCSP stapling is enabled. If your certificate has the TLS feature \"status_request\" enabled and don't enable OCSP Stapling, you could get an TLS error like \"MOZILLA_PKIX_ERROR_REQUIRED_TLS_FEATURE_MISSING\". This can be the case if you use Let's Encrypt with \"OCSP Must Staple\". More information about OCSP stapling can be found [in RFC 7633](https://tools.ietf.org/html/rfc7633).", false),
			"ocsp_verify":                        tools.OptBool("Enables or disables verification of OCSP responses by the server.", false),
			"block_nonpublic_data":               tools.OptBool("Blocks files like .htaccess files or other files not intended for the public.", false),
			"bot_protection":                     tools.OptBool("Block the request when a possibly bad bot is detected and add the originating IP to the managed firewall alias for permanent blocking.", true),
			"gzip":                               tools.OptBool("Compress responses with gzip. Disabling it makes sense if TLS is used and this method of BREACH attack protection is preferred.", true),
			"naxsi_whitelist_srcip":              optSet("Enter a list of IP addresses or CIDR networks which will be whitelisted for the Naxsi rules."),
			"naxsi_extensive_log":                tools.OptBool("Provide a more verbose WAF log for fixing false positives before going live.", false),
			"sendfile":                           tools.OptBool("Allow the daemon to use the sendfile function.", true),
			"client_header_buffer_size":          optIntDefault("Contains the size of a header Buffer. If a header or the request line does not fit into it, a large header buffer will be used.", 1, int64validator.AtLeast(1)),
			"large_client_header_buffers_number": optIntDefault("This field contains the amount of large header buffers. If there are not enough, the server will respond with an HTTP error.", 4, int64validator.AtLeast(1)),
			"large_client_header_buffers_size":   optIntDefault("This field contains the size of large header buffers. If a header or the request line does not fit into it, the server will respond with an HTTP error.", 8, int64validator.AtLeast(1)),
			"security_header":                    optString("Security Header. ID of an `opnsense_nginx_security_header`.", ""),
			"limit_request_connections":          optSet("If you choose multiple limits, the strictest will be used. UUIDs of request/connection limit entries."),
			"max_body_size":                      optString("If the request is larger, it will be rejected with error 413 (Request Entity Too Large). For example, you can enter 200m.", ""),
			"body_buffer_size":                   optString("If the request exceeds this size, it will be written to disk. Enter a number and a unit like 1m.", ""),
			"ip_acl":                             optString("If you select an IP ACL, the client can only access this service if it fulfills this requirement. UUID of an IP ACL.", ""),
			"advanced_acl_server":                optString("Choose a backend for advanced authentication. If nothing is configured, the local database is used. An authentication server name, e.g. `Local Database`.", ""),
			"satisfy":                            optString("All: All access restrictions must be fulfilled; Any: Any of the access restrictions must be fulfilled. One of `\"\"`, `any`, `all`.", "", stringvalidator.OneOf("", "any", "all")),
			"zero_rtt":                           tools.OptBool("If you enable this feature, your website may become vulnerable to replay attacks, but you gain a big performance boost. You can read [RFC 8446](https://tools.ietf.org/html/rfc8446#section-2.3) for more information. The Backend will get a HTTP header \"Early-Data\" which can be used if a short handshake was used. If a response is too risky, answer with [HTTP status code 425](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/425).", false),
			"error_pages":                        optSet("Select custom error pages to display instead of the default builtin error pages. If at least one error page is selected here, all default error pages will be disabled. IDs of `opnsense_nginx_error_page` resources."),
			"proxy_intercept_errors":             tools.OptBool("Intercept responses with codes greater than or equal to 300 and redirect to processing with custom error pages.", false),
			"id":                                 schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the http server.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertHttpServerSchemaToStruct(d *httpServerResourceModel) (*nginx.HttpServer, error) {
	return &nginx.HttpServer{
		Servername:                     api.SelectedMapList(tools.SetToStringSlice(d.ServerNames)),
		SyslogTargets:                  api.SelectedMapList(tools.SetToStringSlice(d.SyslogTargets)),
		ListenHttpAddress:              api.SelectedMapList(tools.SetToStringSlice(d.ListenHTTPAddresses)),
		ListenHttpsAddress:             api.SelectedMapList(tools.SetToStringSlice(d.ListenHttpsAddresses)),
		DefaultServer:                  tools.BoolToString(d.DefaultServer.ValueBool()),
		TlsRejectHandshake:             tools.BoolToString(d.TLSRejectHandshake.ValueBool()),
		ProxyProtocol:                  tools.BoolToString(d.ProxyProtocol.ValueBool()),
		TrustedProxies:                 api.SelectedMapList(tools.SetToStringSlice(d.TrustedProxies)),
		TrustedProxiesAlias:            api.SelectedMap(d.TrustedProxiesAlias.ValueString()),
		RealIpSource:                   api.SelectedMap(d.RealIPSource.ValueString()),
		Locations:                      api.SelectedMapList(tools.SetToStringSlice(d.Locations)),
		Rewrites:                       api.SelectedMapList(tools.SetToStringSlice(d.Rewrites)),
		Root:                           d.Root.ValueString(),
		Certificate:                    api.SelectedMap(d.Certificate.ValueString()),
		Ca:                             api.SelectedMapList(tools.SetToStringSlice(d.ClientCACertificates)),
		VerifyClient:                   api.SelectedMap(d.VerifyClient.ValueString()),
		AccessLogFormat:                api.SelectedMap(d.AccessLogFormat.ValueString()),
		ErrorLogLevel:                  api.SelectedMap(d.ErrorLogLevel.ValueString()),
		LogHandshakes:                  tools.BoolToString(d.LogHandshakes.ValueBool()),
		EnableAcmeSupport:              tools.BoolToString(d.AcmeSupport.ValueBool()),
		Charset:                        api.SelectedMap(d.Charset.ValueString()),
		HttpsOnly:                      tools.BoolToString(d.HttpsOnly.ValueBool()),
		Http2:                          tools.BoolToString(d.HTTP2.ValueBool()),
		EnableHttp3:                    tools.BoolToString(d.HTTP3.ValueBool()),
		TlsProtocols:                   api.SelectedMapList(tools.SetToStringSlice(d.TLSProtocols)),
		TlsCiphers:                     d.TLSCiphers.ValueString(),
		TlsEcdhCurve:                   d.TLSECDHCurve.ValueString(),
		TlsPreferServerCiphers:         tools.BoolToString(d.TLSPreferServerCiphers.ValueBool()),
		Resolver:                       api.SelectedMap(d.Resolver.ValueString()),
		OcspStapling:                   tools.BoolToString(d.OCSPStapling.ValueBool()),
		OcspVerify:                     tools.BoolToString(d.OCSPVerify.ValueBool()),
		BlockNonpublicData:             tools.BoolToString(d.BlockNonpublicData.ValueBool()),
		DisableBotProtection:           tools.BoolToString(!d.BotProtection.ValueBool()),
		DisableGzip:                    tools.BoolToString(!d.Gzip.ValueBool()),
		NaxsiWhitelistSrcip:            api.SelectedMapList(tools.SetToStringSlice(d.NaxsiWhitelistSrcip)),
		NaxsiExtensiveLog:              tools.BoolToString(d.NaxsiExtensiveLog.ValueBool()),
		Sendfile:                       tools.BoolToString(d.Sendfile.ValueBool()),
		ClientHeaderBufferSize:         tools.Int64ToString(d.ClientHeaderBufferSize.ValueInt64()),
		LargeClientHeaderBuffersNumber: tools.Int64ToString(d.LargeClientHeaderBuffersNumber.ValueInt64()),
		LargeClientHeaderBuffersSize:   tools.Int64ToString(d.LargeClientHeaderBuffersSize.ValueInt64()),
		SecurityHeader:                 api.SelectedMap(d.SecurityHeader.ValueString()),
		LimitRequestConnections:        api.SelectedMapList(tools.SetToStringSlice(d.LimitRequestConnections)),
		MaxBodySize:                    d.MaxBodySize.ValueString(),
		BodyBufferSize:                 d.BodyBufferSize.ValueString(),
		IpAcl:                          api.SelectedMap(d.IPACL.ValueString()),
		AdvancedAclServer:              api.SelectedMap(d.AdvancedACLServer.ValueString()),
		Satisfy:                        api.SelectedMap(d.Satisfy.ValueString()),
		ZeroRtt:                        tools.BoolToString(d.ZeroRTT.ValueBool()),
		Errorpages:                     api.SelectedMapList(tools.SetToStringSlice(d.ErrorPages)),
		ProxyInterceptErrors:           tools.BoolToString(d.ProxyInterceptErrors.ValueBool()),
	}, nil
}

func convertHttpServerStructToSchema(d *nginx.HttpServer) (*httpServerResourceModel, error) {
	return &httpServerResourceModel{
		ServerNames:                    tools.StringSliceToSet(d.Servername),
		SyslogTargets:                  tools.StringSliceToSet(d.SyslogTargets),
		ListenHTTPAddresses:            tools.StringSliceToSet(d.ListenHttpAddress),
		ListenHttpsAddresses:           tools.StringSliceToSet(d.ListenHttpsAddress),
		DefaultServer:                  types.BoolValue(tools.StringToBool(d.DefaultServer)),
		TLSRejectHandshake:             types.BoolValue(tools.StringToBool(d.TlsRejectHandshake)),
		ProxyProtocol:                  types.BoolValue(tools.StringToBool(d.ProxyProtocol)),
		TrustedProxies:                 tools.StringSliceToSet(d.TrustedProxies),
		TrustedProxiesAlias:            types.StringValue(d.TrustedProxiesAlias.String()),
		RealIPSource:                   types.StringValue(d.RealIpSource.String()),
		Locations:                      tools.StringSliceToSet(d.Locations),
		Rewrites:                       tools.StringSliceToSet(d.Rewrites),
		Root:                           types.StringValue(d.Root),
		Certificate:                    types.StringValue(d.Certificate.String()),
		ClientCACertificates:           tools.StringSliceToSet(d.Ca),
		VerifyClient:                   types.StringValue(d.VerifyClient.String()),
		AccessLogFormat:                types.StringValue(d.AccessLogFormat.String()),
		ErrorLogLevel:                  types.StringValue(d.ErrorLogLevel.String()),
		LogHandshakes:                  types.BoolValue(tools.StringToBool(d.LogHandshakes)),
		AcmeSupport:                    types.BoolValue(tools.StringToBool(d.EnableAcmeSupport)),
		Charset:                        types.StringValue(d.Charset.String()),
		HttpsOnly:                      types.BoolValue(tools.StringToBool(d.HttpsOnly)),
		HTTP2:                          types.BoolValue(tools.StringToBool(d.Http2)),
		HTTP3:                          types.BoolValue(tools.StringToBool(d.EnableHttp3)),
		TLSProtocols:                   tools.StringSliceToSet(d.TlsProtocols),
		TLSCiphers:                     types.StringValue(d.TlsCiphers),
		TLSECDHCurve:                   types.StringValue(d.TlsEcdhCurve),
		TLSPreferServerCiphers:         types.BoolValue(tools.StringToBool(d.TlsPreferServerCiphers)),
		Resolver:                       types.StringValue(d.Resolver.String()),
		OCSPStapling:                   types.BoolValue(tools.StringToBool(d.OcspStapling)),
		OCSPVerify:                     types.BoolValue(tools.StringToBool(d.OcspVerify)),
		BlockNonpublicData:             types.BoolValue(tools.StringToBool(d.BlockNonpublicData)),
		BotProtection:                  types.BoolValue(!tools.StringToBool(d.DisableBotProtection)),
		Gzip:                           types.BoolValue(!tools.StringToBool(d.DisableGzip)),
		NaxsiWhitelistSrcip:            tools.StringSliceToSet(d.NaxsiWhitelistSrcip),
		NaxsiExtensiveLog:              types.BoolValue(tools.StringToBool(d.NaxsiExtensiveLog)),
		Sendfile:                       types.BoolValue(tools.StringToBool(d.Sendfile)),
		ClientHeaderBufferSize:         types.Int64Value(tools.StringToInt64(d.ClientHeaderBufferSize)),
		LargeClientHeaderBuffersNumber: types.Int64Value(tools.StringToInt64(d.LargeClientHeaderBuffersNumber)),
		LargeClientHeaderBuffersSize:   types.Int64Value(tools.StringToInt64(d.LargeClientHeaderBuffersSize)),
		SecurityHeader:                 types.StringValue(d.SecurityHeader.String()),
		LimitRequestConnections:        tools.StringSliceToSet(d.LimitRequestConnections),
		MaxBodySize:                    types.StringValue(d.MaxBodySize),
		BodyBufferSize:                 types.StringValue(d.BodyBufferSize),
		IPACL:                          types.StringValue(d.IpAcl.String()),
		AdvancedACLServer:              types.StringValue(d.AdvancedAclServer.String()),
		Satisfy:                        types.StringValue(d.Satisfy.String()),
		ZeroRTT:                        types.BoolValue(tools.StringToBool(d.ZeroRtt)),
		ErrorPages:                     tools.StringSliceToSet(d.Errorpages),
		ProxyInterceptErrors:           types.BoolValue(tools.StringToBool(d.ProxyInterceptErrors)),
	}, nil
}
