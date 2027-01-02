package nginx

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type securityHeaderResourceModel struct {
	Description                              types.String `tfsdk:"description"`
	Referrer                                 types.String `tfsdk:"referrer"`
	Xssprotection                            types.String `tfsdk:"xssprotection"`
	ContentTypeOptions                       types.Bool   `tfsdk:"content_type_options"`
	StrictTransportSecurityTime              types.Int64  `tfsdk:"strict_transport_security_time"`
	StrictTransportSecurityIncludeSubdomains types.Bool   `tfsdk:"strict_transport_security_include_subdomains"`
	StrictTransportSecurityPreload           types.Bool   `tfsdk:"strict_transport_security_preload"`
	CSPEnabled                               types.Bool   `tfsdk:"csp_enabled"`
	CSPLogViolations                         types.Bool   `tfsdk:"csp_log_violations"`
	CSPReportOnly                            types.Bool   `tfsdk:"csp_report_only"`
	CSPDefaultSrcEnabled                     types.Bool   `tfsdk:"csp_default_src_enabled"`
	CSPDefaultSrcDataUrls                    types.Bool   `tfsdk:"csp_default_src_data_urls"`
	CSPDefaultSrcHTTPUrls                    types.Set    `tfsdk:"csp_default_src_http_urls"`
	CSPDefaultSrcInline                      types.Bool   `tfsdk:"csp_default_src_inline"`
	CSPDefaultSrcEval                        types.Bool   `tfsdk:"csp_default_src_eval"`
	CSPDefaultSrcSelf                        types.Bool   `tfsdk:"csp_default_src_self"`
	CSPDefaultSrcBlob                        types.Bool   `tfsdk:"csp_default_src_blob"`
	CSPDefaultSrcMediastream                 types.Bool   `tfsdk:"csp_default_src_mediastream"`
	CSPDefaultSrcFilesystem                  types.Bool   `tfsdk:"csp_default_src_filesystem"`
	CSPDefaultSrcNone                        types.Bool   `tfsdk:"csp_default_src_none"`
	CSPScriptSrcEnabled                      types.Bool   `tfsdk:"csp_script_src_enabled"`
	CSPScriptSrcDataUrls                     types.Bool   `tfsdk:"csp_script_src_data_urls"`
	CSPScriptSrcHTTPUrls                     types.Set    `tfsdk:"csp_script_src_http_urls"`
	CSPScriptSrcInline                       types.Bool   `tfsdk:"csp_script_src_inline"`
	CSPScriptSrcEval                         types.Bool   `tfsdk:"csp_script_src_eval"`
	CSPScriptSrcSelf                         types.Bool   `tfsdk:"csp_script_src_self"`
	CSPScriptSrcBlob                         types.Bool   `tfsdk:"csp_script_src_blob"`
	CSPScriptSrcMediastream                  types.Bool   `tfsdk:"csp_script_src_mediastream"`
	CSPScriptSrcFilesystem                   types.Bool   `tfsdk:"csp_script_src_filesystem"`
	CSPScriptSrcNone                         types.Bool   `tfsdk:"csp_script_src_none"`
	CSPImgSrcEnabled                         types.Bool   `tfsdk:"csp_img_src_enabled"`
	CSPImgSrcDataUrls                        types.Bool   `tfsdk:"csp_img_src_data_urls"`
	CSPImgSrcHTTPUrls                        types.Set    `tfsdk:"csp_img_src_http_urls"`
	CSPImgSrcInline                          types.Bool   `tfsdk:"csp_img_src_inline"`
	CSPImgSrcEval                            types.Bool   `tfsdk:"csp_img_src_eval"`
	CSPImgSrcSelf                            types.Bool   `tfsdk:"csp_img_src_self"`
	CSPImgSrcBlob                            types.Bool   `tfsdk:"csp_img_src_blob"`
	CSPImgSrcMediastream                     types.Bool   `tfsdk:"csp_img_src_mediastream"`
	CSPImgSrcFilesystem                      types.Bool   `tfsdk:"csp_img_src_filesystem"`
	CSPImgSrcNone                            types.Bool   `tfsdk:"csp_img_src_none"`
	CSPStyleSrcEnabled                       types.Bool   `tfsdk:"csp_style_src_enabled"`
	CSPStyleSrcDataUrls                      types.Bool   `tfsdk:"csp_style_src_data_urls"`
	CSPStyleSrcHTTPUrls                      types.Set    `tfsdk:"csp_style_src_http_urls"`
	CSPStyleSrcInline                        types.Bool   `tfsdk:"csp_style_src_inline"`
	CSPStyleSrcEval                          types.Bool   `tfsdk:"csp_style_src_eval"`
	CSPStyleSrcSelf                          types.Bool   `tfsdk:"csp_style_src_self"`
	CSPStyleSrcBlob                          types.Bool   `tfsdk:"csp_style_src_blob"`
	CSPStyleSrcMediastream                   types.Bool   `tfsdk:"csp_style_src_mediastream"`
	CSPStyleSrcFilesystem                    types.Bool   `tfsdk:"csp_style_src_filesystem"`
	CSPStyleSrcNone                          types.Bool   `tfsdk:"csp_style_src_none"`
	CSPMediaSrcEnabled                       types.Bool   `tfsdk:"csp_media_src_enabled"`
	CSPMediaSrcDataUrls                      types.Bool   `tfsdk:"csp_media_src_data_urls"`
	CSPMediaSrcHTTPUrls                      types.Set    `tfsdk:"csp_media_src_http_urls"`
	CSPMediaSrcInline                        types.Bool   `tfsdk:"csp_media_src_inline"`
	CSPMediaSrcEval                          types.Bool   `tfsdk:"csp_media_src_eval"`
	CSPMediaSrcSelf                          types.Bool   `tfsdk:"csp_media_src_self"`
	CSPMediaSrcBlob                          types.Bool   `tfsdk:"csp_media_src_blob"`
	CSPMediaSrcMediastream                   types.Bool   `tfsdk:"csp_media_src_mediastream"`
	CSPMediaSrcFilesystem                    types.Bool   `tfsdk:"csp_media_src_filesystem"`
	CSPMediaSrcNone                          types.Bool   `tfsdk:"csp_media_src_none"`
	CSPFontSrcEnabled                        types.Bool   `tfsdk:"csp_font_src_enabled"`
	CSPFontSrcDataUrls                       types.Bool   `tfsdk:"csp_font_src_data_urls"`
	CSPFontSrcHTTPUrls                       types.Set    `tfsdk:"csp_font_src_http_urls"`
	CSPFontSrcInline                         types.Bool   `tfsdk:"csp_font_src_inline"`
	CSPFontSrcEval                           types.Bool   `tfsdk:"csp_font_src_eval"`
	CSPFontSrcSelf                           types.Bool   `tfsdk:"csp_font_src_self"`
	CSPFontSrcBlob                           types.Bool   `tfsdk:"csp_font_src_blob"`
	CSPFontSrcMediastream                    types.Bool   `tfsdk:"csp_font_src_mediastream"`
	CSPFontSrcFilesystem                     types.Bool   `tfsdk:"csp_font_src_filesystem"`
	CSPFontSrcNone                           types.Bool   `tfsdk:"csp_font_src_none"`
	CSPFrameSrcEnabled                       types.Bool   `tfsdk:"csp_frame_src_enabled"`
	CSPFrameSrcDataUrls                      types.Bool   `tfsdk:"csp_frame_src_data_urls"`
	CSPFrameSrcHTTPUrls                      types.Set    `tfsdk:"csp_frame_src_http_urls"`
	CSPFrameSrcInline                        types.Bool   `tfsdk:"csp_frame_src_inline"`
	CSPFrameSrcEval                          types.Bool   `tfsdk:"csp_frame_src_eval"`
	CSPFrameSrcSelf                          types.Bool   `tfsdk:"csp_frame_src_self"`
	CSPFrameSrcBlob                          types.Bool   `tfsdk:"csp_frame_src_blob"`
	CSPFrameSrcMediastream                   types.Bool   `tfsdk:"csp_frame_src_mediastream"`
	CSPFrameSrcFilesystem                    types.Bool   `tfsdk:"csp_frame_src_filesystem"`
	CSPFrameSrcNone                          types.Bool   `tfsdk:"csp_frame_src_none"`
	CSPFrameAncestorsEnabled                 types.Bool   `tfsdk:"csp_frame_ancestors_enabled"`
	CSPFrameAncestorsDataUrls                types.Bool   `tfsdk:"csp_frame_ancestors_data_urls"`
	CSPFrameAncestorsHTTPUrls                types.Set    `tfsdk:"csp_frame_ancestors_http_urls"`
	CSPFrameAncestorsSelf                    types.Bool   `tfsdk:"csp_frame_ancestors_self"`
	CSPFrameAncestorsBlob                    types.Bool   `tfsdk:"csp_frame_ancestors_blob"`
	CSPFrameAncestorsMediastream             types.Bool   `tfsdk:"csp_frame_ancestors_mediastream"`
	CSPFrameAncestorsFilesystem              types.Bool   `tfsdk:"csp_frame_ancestors_filesystem"`
	CSPFrameAncestorsNone                    types.Bool   `tfsdk:"csp_frame_ancestors_none"`
	CSPConnectSrcEnabled                     types.Bool   `tfsdk:"csp_connect_src_enabled"`
	CSPConnectSrcHTTPUrls                    types.Set    `tfsdk:"csp_connect_src_http_urls"`
	CSPConnectSrcNone                        types.Bool   `tfsdk:"csp_connect_src_none"`
	CSPWorkerSrcEnabled                      types.Bool   `tfsdk:"csp_worker_src_enabled"`
	CSPWorkerSrcDataUrls                     types.Bool   `tfsdk:"csp_worker_src_data_urls"`
	CSPWorkerSrcHTTPUrls                     types.Set    `tfsdk:"csp_worker_src_http_urls"`
	CSPWorkerSrcInline                       types.Bool   `tfsdk:"csp_worker_src_inline"`
	CSPWorkerSrcEval                         types.Bool   `tfsdk:"csp_worker_src_eval"`
	CSPWorkerSrcSelf                         types.Bool   `tfsdk:"csp_worker_src_self"`
	CSPWorkerSrcBlob                         types.Bool   `tfsdk:"csp_worker_src_blob"`
	CSPWorkerSrcFilesystem                   types.Bool   `tfsdk:"csp_worker_src_filesystem"`
	CSPWorkerSrcNone                         types.Bool   `tfsdk:"csp_worker_src_none"`
	CSPFormActionEnabled                     types.Bool   `tfsdk:"csp_form_action_enabled"`
	CSPFormActionDataUrls                    types.Bool   `tfsdk:"csp_form_action_data_urls"`
	CSPFormActionHTTPUrls                    types.Set    `tfsdk:"csp_form_action_http_urls"`
	CSPFormActionInline                      types.Bool   `tfsdk:"csp_form_action_inline"`
	CSPFormActionEval                        types.Bool   `tfsdk:"csp_form_action_eval"`
	CSPFormActionSelf                        types.Bool   `tfsdk:"csp_form_action_self"`
	CSPFormActionBlob                        types.Bool   `tfsdk:"csp_form_action_blob"`
	CSPFormActionMediastream                 types.Bool   `tfsdk:"csp_form_action_mediastream"`
	CSPFormActionFilesystem                  types.Bool   `tfsdk:"csp_form_action_filesystem"`
	CSPFormActionNone                        types.Bool   `tfsdk:"csp_form_action_none"`

	Id types.String `tfsdk:"id"`
}

func securityHeaderResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A set of HTTP security headers nginx adds to responses (Services > Nginx > Configuration > HTTP(S) > Security Headers). Requires the `os-nginx` plugin.",
		Attributes: map[string]schema.Attribute{
			"description":                    schema.StringAttribute{MarkdownDescription: "This is only for your reference.", Required: true},
			"referrer":                       optString("Same Origin: The header will be sent if you stay on the same server using the same protocol (no data leak) No Referrer When Downgrade: Prevents sending a referrer when switching from HTTPS to HTTP Origin, Strict-Origin: Always send the header but no path or query information. Strict Origin additionally suppressed the header on downgrades. (Strict) Origin When Cross Origin: Full Referrer on the same origin, and like (Strict) Origin when cross domain. Unsafe URL: Sends the full URL to all pages. One of `\"\"`, `no-referrer`, `no-referrer-when-downgrade`, `same-origin`, `origin`, `strict-origin`, `strict-origin-when-cross-origin`, `origin-when-cross-origin`, `unsafe-url`.", "", stringvalidator.OneOf("", "no-referrer", "no-referrer-when-downgrade", "same-origin", "origin", "strict-origin", "strict-origin-when-cross-origin", "origin-when-cross-origin", "unsafe-url")),
			"xssprotection":                  optString("Block: The browser should block the response Off: Allow Anything On: The Browser decides how to handle it. One of `\"\"`, `1; mode=block`, `0`, `1`.", "", stringvalidator.OneOf("", "1; mode=block", "0", "1")),
			"content_type_options":           tools.OptBool("Don't Sniff Content Type.", false),
			"strict_transport_security_time": optInt("A time in seconds in which the transport security (TLS) should be enforced."),
			"strict_transport_security_include_subdomains": tools.OptBool("If checked, also subdomains are affected.", true),
			"strict_transport_security_preload":            tools.OptBool("If checked, the preload directive is added. Google maintains [an HSTS preload service](https://hstspreload.org/). By following the guidelines and successfully submitting your domain, browsers will never connect to your domain using an insecure connection. While the service is hosted by Google, all browsers have stated an intent to use (or actually started using) the preload list. However, it is not part of the HSTS specification and should not be treated as official.", false),
			"csp_enabled":                                  tools.OptBool("If checked, the Content Security Policy (CSP) header is enabled. A detailed configuration is still required via the other tabs of this sheet.", false),
			"csp_log_violations":                           tools.OptBool("If checked, the plugin collects CSP violation reports and stores one JSON document per line under /var/log/nginx/csp_violations.log. You can use that file to check for XSS attempts or broken web pages where the CSP denied access to a resource.", false),
			"csp_report_only":                              tools.OptBool("If checked, the CSP is not enforced (learning mode).", false),
			"csp_default_src_enabled":                      tools.OptBool("If checked, this part of the CSP is enabled.", false),
			"csp_default_src_data_urls":                    tools.OptBool("Data URLs are used to embed files into HTML (for example images written directly into the src attribute).", false),
			"csp_default_src_http_urls":                    optSet("Allow loading files over HTTP(S) allows downloading of content over other domains or CDNs. You can use wildcards here like https://*.example.com."),
			"csp_default_src_inline":                       tools.OptBool("Checking this directive allows to use scripts or styles directly embedded in in the HTML content. Examples are the script and the style tags.", false),
			"csp_default_src_eval":                         tools.OptBool("Checking this box allows functions like eval or createFunction in JS, or style attributes for CSS.", false),
			"csp_default_src_self":                         tools.OptBool("Allows everything from the same site (path can differ, but host, protocol and port need to be the same).", false),
			"csp_default_src_blob":                         tools.OptBool("Allows to use blobs as a data source. This usually is content, which is somehow generated in JavaScript.", false),
			"csp_default_src_mediastream":                  tools.OptBool("Enable Media Streams.", false),
			"csp_default_src_filesystem":                   tools.OptBool("Enable File System URLs.", false),
			"csp_default_src_none":                         tools.OptBool("If this checkbox is checked, all other settings for this directive are ignored and everything will be forbidden.", false),
			"csp_script_src_enabled":                       tools.OptBool("If checked, this part of the CSP is enabled.", false),
			"csp_script_src_data_urls":                     tools.OptBool("Data URLs are used to embed files into HTML (for example images written directly into the src attribute).", false),
			"csp_script_src_http_urls":                     optSet("Allow loading files over HTTP(S) allows downloading of content over other domains or CDNs. You can use wildcards here like https://*.example.com."),
			"csp_script_src_inline":                        tools.OptBool("Checking this directive allows to use scripts or styles directly embedded in in the HTML content. Examples are the script and the style tags.", false),
			"csp_script_src_eval":                          tools.OptBool("Checking this box allows functions like eval or createFunction in JS, or style attributes for CSS.", false),
			"csp_script_src_self":                          tools.OptBool("Allows everything from the same site (path can differ, but host, protocol and port need to be the same).", false),
			"csp_script_src_blob":                          tools.OptBool("Allows to use blobs as a data source. This usually is content, which is somehow generated in JavaScript.", false),
			"csp_script_src_mediastream":                   tools.OptBool("Enable Media Streams.", false),
			"csp_script_src_filesystem":                    tools.OptBool("Enable File System URLs.", false),
			"csp_script_src_none":                          tools.OptBool("If this checkbox is checked, all other settings for this directive are ignored and everything will be forbidden.", false),
			"csp_img_src_enabled":                          tools.OptBool("If checked, this part of the CSP is enabled.", false),
			"csp_img_src_data_urls":                        tools.OptBool("Data URLs are used to embed files into HTML (for example images written directly into the src attribute).", false),
			"csp_img_src_http_urls":                        optSet("Allow loading files over HTTP(S) allows downloading of content over other domains or CDNs. You can use wildcards here like https://*.example.com."),
			"csp_img_src_inline":                           tools.OptBool("Checking this directive allows to use scripts or styles directly embedded in in the HTML content. Examples are the script and the style tags.", false),
			"csp_img_src_eval":                             tools.OptBool("Checking this box allows functions like eval or createFunction in JS, or style attributes for CSS.", false),
			"csp_img_src_self":                             tools.OptBool("Allows everything from the same site (path can differ, but host, protocol and port need to be the same).", false),
			"csp_img_src_blob":                             tools.OptBool("Allows to use blobs as a data source. This usually is content, which is somehow generated in JavaScript.", false),
			"csp_img_src_mediastream":                      tools.OptBool("Enable Media Streams.", false),
			"csp_img_src_filesystem":                       tools.OptBool("Enable File System URLs.", false),
			"csp_img_src_none":                             tools.OptBool("If this checkbox is checked, all other settings for this directive are ignored and everything will be forbidden.", false),
			"csp_style_src_enabled":                        tools.OptBool("If checked, this part of the CSP is enabled.", false),
			"csp_style_src_data_urls":                      tools.OptBool("Data URLs are used to embed files into HTML (for example images written directly into the src attribute).", false),
			"csp_style_src_http_urls":                      optSet("Allow loading files over HTTP(S) allows downloading of content over other domains or CDNs. You can use wildcards here like https://*.example.com."),
			"csp_style_src_inline":                         tools.OptBool("Checking this directive allows to use scripts or styles directly embedded in in the HTML content. Examples are the script and the style tags.", false),
			"csp_style_src_eval":                           tools.OptBool("Checking this box allows functions like eval or createFunction in JS, or style attributes for CSS.", false),
			"csp_style_src_self":                           tools.OptBool("Allows everything from the same site (path can differ, but host, protocol and port need to be the same).", false),
			"csp_style_src_blob":                           tools.OptBool("Allows to use blobs as a data source. This usually is content, which is somehow generated in JavaScript.", false),
			"csp_style_src_mediastream":                    tools.OptBool("Enable Media Streams.", false),
			"csp_style_src_filesystem":                     tools.OptBool("Enable File System URLs.", false),
			"csp_style_src_none":                           tools.OptBool("If this checkbox is checked, all other settings for this directive are ignored and everything will be forbidden.", false),
			"csp_media_src_enabled":                        tools.OptBool("If checked, this part of the CSP is enabled.", false),
			"csp_media_src_data_urls":                      tools.OptBool("Data URLs are used to embed files into HTML (for example images written directly into the src attribute).", false),
			"csp_media_src_http_urls":                      optSet("Allow loading files over HTTP(S) allows downloading of content over other domains or CDNs. You can use wildcards here like https://*.example.com."),
			"csp_media_src_inline":                         tools.OptBool("Checking this directive allows to use scripts or styles directly embedded in in the HTML content. Examples are the script and the style tags.", false),
			"csp_media_src_eval":                           tools.OptBool("Checking this box allows functions like eval or createFunction in JS, or style attributes for CSS.", false),
			"csp_media_src_self":                           tools.OptBool("Allows everything from the same site (path can differ, but host, protocol and port need to be the same).", false),
			"csp_media_src_blob":                           tools.OptBool("Allows to use blobs as a data source. This usually is content, which is somehow generated in JavaScript.", false),
			"csp_media_src_mediastream":                    tools.OptBool("Enable Media Streams.", false),
			"csp_media_src_filesystem":                     tools.OptBool("Enable File System URLs.", false),
			"csp_media_src_none":                           tools.OptBool("If this checkbox is checked, all other settings for this directive are ignored and everything will be forbidden.", false),
			"csp_font_src_enabled":                         tools.OptBool("If checked, this part of the CSP is enabled.", false),
			"csp_font_src_data_urls":                       tools.OptBool("Data URLs are used to embed files into HTML (for example images written directly into the src attribute).", false),
			"csp_font_src_http_urls":                       optSet("Allow loading files over HTTP(S) allows downloading of content over other domains or CDNs. You can use wildcards here like https://*.example.com."),
			"csp_font_src_inline":                          tools.OptBool("Checking this directive allows to use scripts or styles directly embedded in in the HTML content. Examples are the script and the style tags.", false),
			"csp_font_src_eval":                            tools.OptBool("Checking this box allows functions like eval or createFunction in JS, or style attributes for CSS.", false),
			"csp_font_src_self":                            tools.OptBool("Allows everything from the same site (path can differ, but host, protocol and port need to be the same).", false),
			"csp_font_src_blob":                            tools.OptBool("Allows to use blobs as a data source. This usually is content, which is somehow generated in JavaScript.", false),
			"csp_font_src_mediastream":                     tools.OptBool("Enable Media Streams.", false),
			"csp_font_src_filesystem":                      tools.OptBool("Enable File System URLs.", false),
			"csp_font_src_none":                            tools.OptBool("If this checkbox is checked, all other settings for this directive are ignored and everything will be forbidden.", false),
			"csp_frame_src_enabled":                        tools.OptBool("If checked, this part of the CSP is enabled.", false),
			"csp_frame_src_data_urls":                      tools.OptBool("Data URLs are used to embed files into HTML (for example images written directly into the src attribute).", false),
			"csp_frame_src_http_urls":                      optSet("Allow loading files over HTTP(S) allows downloading of content over other domains or CDNs. You can use wildcards here like https://*.example.com."),
			"csp_frame_src_inline":                         tools.OptBool("Checking this directive allows to use scripts or styles directly embedded in in the HTML content. Examples are the script and the style tags.", false),
			"csp_frame_src_eval":                           tools.OptBool("Checking this box allows functions like eval or createFunction in JS, or style attributes for CSS.", false),
			"csp_frame_src_self":                           tools.OptBool("Allows everything from the same site (path can differ, but host, protocol and port need to be the same).", false),
			"csp_frame_src_blob":                           tools.OptBool("Allows to use blobs as a data source. This usually is content, which is somehow generated in JavaScript.", false),
			"csp_frame_src_mediastream":                    tools.OptBool("Enable Media Streams.", false),
			"csp_frame_src_filesystem":                     tools.OptBool("Enable File System URLs.", false),
			"csp_frame_src_none":                           tools.OptBool("If this checkbox is checked, all other settings for this directive are ignored and everything will be forbidden.", false),
			"csp_frame_ancestors_enabled":                  tools.OptBool("If checked, this part of the CSP is enabled.", false),
			"csp_frame_ancestors_data_urls":                tools.OptBool("Data URLs are used to embed files into HTML (for example images written directly into the src attribute).", false),
			"csp_frame_ancestors_http_urls":                optSet("Allow loading files over HTTP(S) allows downloading of content over other domains or CDNs. You can use wildcards here like https://*.example.com."),
			"csp_frame_ancestors_self":                     tools.OptBool("Allows everything from the same site (path can differ, but host, protocol and port need to be the same).", false),
			"csp_frame_ancestors_blob":                     tools.OptBool("Allows to use blobs as a data source. This usually is content, which is somehow generated in JavaScript.", false),
			"csp_frame_ancestors_mediastream":              tools.OptBool("Enable Media Streams.", false),
			"csp_frame_ancestors_filesystem":               tools.OptBool("Enable File System URLs.", false),
			"csp_frame_ancestors_none":                     tools.OptBool("If this checkbox is checked, all other settings for this directive are ignored and everything will be forbidden.", false),
			"csp_connect_src_enabled":                      tools.OptBool("If checked, this part of the CSP is enabled.", false),
			"csp_connect_src_http_urls":                    optSet("Allow connecting to websockets. You can use wildcards here like wss://*.example.com."),
			"csp_connect_src_none":                         tools.OptBool("If this checkbox is checked, all other settings for this directive are ignored and everything will be forbidden.", false),
			"csp_worker_src_enabled":                       tools.OptBool("If checked, this part of the CSP is enabled.", false),
			"csp_worker_src_data_urls":                     tools.OptBool("Data URLs are used to embed files into HTML (for example images written directly into the src attribute).", false),
			"csp_worker_src_http_urls":                     optSet("Allow loading files over HTTP(S) allows downloading of content over other domains or CDNs. You can use wildcards here like https://*.example.com."),
			"csp_worker_src_inline":                        tools.OptBool("Checking this directive allows to use scripts or styles directly embedded in in the HTML content. Examples are the script and the style tags.", false),
			"csp_worker_src_eval":                          tools.OptBool("Checking this box allows functions like eval or createFunction in JS, or style attributes for CSS.", false),
			"csp_worker_src_self":                          tools.OptBool("Allows everything from the same site (path can differ, but host, protocol and port need to be the same).", false),
			"csp_worker_src_blob":                          tools.OptBool("Allows to use blobs as a data source. This usually is content, which is somehow generated in JavaScript.", false),
			"csp_worker_src_filesystem":                    tools.OptBool("Enable File System URLs.", false),
			"csp_worker_src_none":                          tools.OptBool("If this checkbox is checked, all other settings for this directive are ignored and everything will be forbidden.", false),
			"csp_form_action_enabled":                      tools.OptBool("If checked, this part of the CSP is enabled.", false),
			"csp_form_action_data_urls":                    tools.OptBool("Data URLs are used to embed files into HTML (for example images written directly into the src attribute).", false),
			"csp_form_action_http_urls":                    optSet("Allow loading files over HTTP(S) allows downloading of content over other domains or CDNs. You can use wildcards here like https://*.example.com."),
			"csp_form_action_inline":                       tools.OptBool("Checking this directive allows to use scripts or styles directly embedded in in the HTML content. Examples are the script and the style tags.", false),
			"csp_form_action_eval":                         tools.OptBool("Checking this box allows functions like eval or createFunction in JS, or style attributes for CSS.", false),
			"csp_form_action_self":                         tools.OptBool("Allows everything from the same site (path can differ, but host, protocol and port need to be the same).", false),
			"csp_form_action_blob":                         tools.OptBool("Allows to use blobs as a data source. This usually is content, which is somehow generated in JavaScript.", false),
			"csp_form_action_mediastream":                  tools.OptBool("Enable Media Streams.", false),
			"csp_form_action_filesystem":                   tools.OptBool("Enable File System URLs.", false),
			"csp_form_action_none":                         tools.OptBool("If this checkbox is checked, all other settings for this directive are ignored and everything will be forbidden.", false),
			"id":                                           schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the security header.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSecurityHeaderSchemaToStruct(d *securityHeaderResourceModel) (*nginx.SecurityHeader, error) {
	return &nginx.SecurityHeader{
		Description:                              d.Description.ValueString(),
		Referrer:                                 api.SelectedMap(d.Referrer.ValueString()),
		Xssprotection:                            api.SelectedMap(d.Xssprotection.ValueString()),
		ContentTypeOptions:                       tools.BoolToString(d.ContentTypeOptions.ValueBool()),
		StrictTransportSecurityTime:              tools.IntOrEmpty(d.StrictTransportSecurityTime),
		StrictTransportSecurityIncludeSubdomains: tools.BoolToString(d.StrictTransportSecurityIncludeSubdomains.ValueBool()),
		StrictTransportSecurityPreload:           tools.BoolToString(d.StrictTransportSecurityPreload.ValueBool()),
		EnableCsp:                                tools.BoolToString(d.CSPEnabled.ValueBool()),
		CspLogViolations:                         tools.BoolToString(d.CSPLogViolations.ValueBool()),
		CspReportOnly:                            tools.BoolToString(d.CSPReportOnly.ValueBool()),
		CspDefaultSrcEnabled:                     tools.BoolToString(d.CSPDefaultSrcEnabled.ValueBool()),
		CspDefaultSrcDataUrls:                    tools.BoolToString(d.CSPDefaultSrcDataUrls.ValueBool()),
		CspDefaultSrcHttpUrls:                    api.SelectedMapList(tools.SetToStringSlice(d.CSPDefaultSrcHTTPUrls)),
		CspDefaultSrcInline:                      tools.BoolToString(d.CSPDefaultSrcInline.ValueBool()),
		CspDefaultSrcEval:                        tools.BoolToString(d.CSPDefaultSrcEval.ValueBool()),
		CspDefaultSrcSelf:                        tools.BoolToString(d.CSPDefaultSrcSelf.ValueBool()),
		CspDefaultSrcBlob:                        tools.BoolToString(d.CSPDefaultSrcBlob.ValueBool()),
		CspDefaultSrcMediastream:                 tools.BoolToString(d.CSPDefaultSrcMediastream.ValueBool()),
		CspDefaultSrcFilesystem:                  tools.BoolToString(d.CSPDefaultSrcFilesystem.ValueBool()),
		CspDefaultSrcNone:                        tools.BoolToString(d.CSPDefaultSrcNone.ValueBool()),
		CspScriptSrcEnabled:                      tools.BoolToString(d.CSPScriptSrcEnabled.ValueBool()),
		CspScriptSrcDataUrls:                     tools.BoolToString(d.CSPScriptSrcDataUrls.ValueBool()),
		CspScriptSrcHttpUrls:                     api.SelectedMapList(tools.SetToStringSlice(d.CSPScriptSrcHTTPUrls)),
		CspScriptSrcInline:                       tools.BoolToString(d.CSPScriptSrcInline.ValueBool()),
		CspScriptSrcEval:                         tools.BoolToString(d.CSPScriptSrcEval.ValueBool()),
		CspScriptSrcSelf:                         tools.BoolToString(d.CSPScriptSrcSelf.ValueBool()),
		CspScriptSrcBlob:                         tools.BoolToString(d.CSPScriptSrcBlob.ValueBool()),
		CspScriptSrcMediastream:                  tools.BoolToString(d.CSPScriptSrcMediastream.ValueBool()),
		CspScriptSrcFilesystem:                   tools.BoolToString(d.CSPScriptSrcFilesystem.ValueBool()),
		CspScriptSrcNone:                         tools.BoolToString(d.CSPScriptSrcNone.ValueBool()),
		CspImgSrcEnabled:                         tools.BoolToString(d.CSPImgSrcEnabled.ValueBool()),
		CspImgSrcDataUrls:                        tools.BoolToString(d.CSPImgSrcDataUrls.ValueBool()),
		CspImgSrcHttpUrls:                        api.SelectedMapList(tools.SetToStringSlice(d.CSPImgSrcHTTPUrls)),
		CspImgSrcInline:                          tools.BoolToString(d.CSPImgSrcInline.ValueBool()),
		CspImgSrcEval:                            tools.BoolToString(d.CSPImgSrcEval.ValueBool()),
		CspImgSrcSelf:                            tools.BoolToString(d.CSPImgSrcSelf.ValueBool()),
		CspImgSrcBlob:                            tools.BoolToString(d.CSPImgSrcBlob.ValueBool()),
		CspImgSrcMediastream:                     tools.BoolToString(d.CSPImgSrcMediastream.ValueBool()),
		CspImgSrcFilesystem:                      tools.BoolToString(d.CSPImgSrcFilesystem.ValueBool()),
		CspImgSrcNone:                            tools.BoolToString(d.CSPImgSrcNone.ValueBool()),
		CspStyleSrcEnabled:                       tools.BoolToString(d.CSPStyleSrcEnabled.ValueBool()),
		CspStyleSrcDataUrls:                      tools.BoolToString(d.CSPStyleSrcDataUrls.ValueBool()),
		CspStyleSrcHttpUrls:                      api.SelectedMapList(tools.SetToStringSlice(d.CSPStyleSrcHTTPUrls)),
		CspStyleSrcInline:                        tools.BoolToString(d.CSPStyleSrcInline.ValueBool()),
		CspStyleSrcEval:                          tools.BoolToString(d.CSPStyleSrcEval.ValueBool()),
		CspStyleSrcSelf:                          tools.BoolToString(d.CSPStyleSrcSelf.ValueBool()),
		CspStyleSrcBlob:                          tools.BoolToString(d.CSPStyleSrcBlob.ValueBool()),
		CspStyleSrcMediastream:                   tools.BoolToString(d.CSPStyleSrcMediastream.ValueBool()),
		CspStyleSrcFilesystem:                    tools.BoolToString(d.CSPStyleSrcFilesystem.ValueBool()),
		CspStyleSrcNone:                          tools.BoolToString(d.CSPStyleSrcNone.ValueBool()),
		CspMediaSrcEnabled:                       tools.BoolToString(d.CSPMediaSrcEnabled.ValueBool()),
		CspMediaSrcDataUrls:                      tools.BoolToString(d.CSPMediaSrcDataUrls.ValueBool()),
		CspMediaSrcHttpUrls:                      api.SelectedMapList(tools.SetToStringSlice(d.CSPMediaSrcHTTPUrls)),
		CspMediaSrcInline:                        tools.BoolToString(d.CSPMediaSrcInline.ValueBool()),
		CspMediaSrcEval:                          tools.BoolToString(d.CSPMediaSrcEval.ValueBool()),
		CspMediaSrcSelf:                          tools.BoolToString(d.CSPMediaSrcSelf.ValueBool()),
		CspMediaSrcBlob:                          tools.BoolToString(d.CSPMediaSrcBlob.ValueBool()),
		CspMediaSrcMediastream:                   tools.BoolToString(d.CSPMediaSrcMediastream.ValueBool()),
		CspMediaSrcFilesystem:                    tools.BoolToString(d.CSPMediaSrcFilesystem.ValueBool()),
		CspMediaSrcNone:                          tools.BoolToString(d.CSPMediaSrcNone.ValueBool()),
		CspFontSrcEnabled:                        tools.BoolToString(d.CSPFontSrcEnabled.ValueBool()),
		CspFontSrcDataUrls:                       tools.BoolToString(d.CSPFontSrcDataUrls.ValueBool()),
		CspFontSrcHttpUrls:                       api.SelectedMapList(tools.SetToStringSlice(d.CSPFontSrcHTTPUrls)),
		CspFontSrcInline:                         tools.BoolToString(d.CSPFontSrcInline.ValueBool()),
		CspFontSrcEval:                           tools.BoolToString(d.CSPFontSrcEval.ValueBool()),
		CspFontSrcSelf:                           tools.BoolToString(d.CSPFontSrcSelf.ValueBool()),
		CspFontSrcBlob:                           tools.BoolToString(d.CSPFontSrcBlob.ValueBool()),
		CspFontSrcMediastream:                    tools.BoolToString(d.CSPFontSrcMediastream.ValueBool()),
		CspFontSrcFilesystem:                     tools.BoolToString(d.CSPFontSrcFilesystem.ValueBool()),
		CspFontSrcNone:                           tools.BoolToString(d.CSPFontSrcNone.ValueBool()),
		CspFrameSrcEnabled:                       tools.BoolToString(d.CSPFrameSrcEnabled.ValueBool()),
		CspFrameSrcDataUrls:                      tools.BoolToString(d.CSPFrameSrcDataUrls.ValueBool()),
		CspFrameSrcHttpUrls:                      api.SelectedMapList(tools.SetToStringSlice(d.CSPFrameSrcHTTPUrls)),
		CspFrameSrcInline:                        tools.BoolToString(d.CSPFrameSrcInline.ValueBool()),
		CspFrameSrcEval:                          tools.BoolToString(d.CSPFrameSrcEval.ValueBool()),
		CspFrameSrcSelf:                          tools.BoolToString(d.CSPFrameSrcSelf.ValueBool()),
		CspFrameSrcBlob:                          tools.BoolToString(d.CSPFrameSrcBlob.ValueBool()),
		CspFrameSrcMediastream:                   tools.BoolToString(d.CSPFrameSrcMediastream.ValueBool()),
		CspFrameSrcFilesystem:                    tools.BoolToString(d.CSPFrameSrcFilesystem.ValueBool()),
		CspFrameSrcNone:                          tools.BoolToString(d.CSPFrameSrcNone.ValueBool()),
		CspFrameAncestorsEnabled:                 tools.BoolToString(d.CSPFrameAncestorsEnabled.ValueBool()),
		CspFrameAncestorsDataUrls:                tools.BoolToString(d.CSPFrameAncestorsDataUrls.ValueBool()),
		CspFrameAncestorsHttpUrls:                api.SelectedMapList(tools.SetToStringSlice(d.CSPFrameAncestorsHTTPUrls)),
		CspFrameAncestorsSelf:                    tools.BoolToString(d.CSPFrameAncestorsSelf.ValueBool()),
		CspFrameAncestorsBlob:                    tools.BoolToString(d.CSPFrameAncestorsBlob.ValueBool()),
		CspFrameAncestorsMediastream:             tools.BoolToString(d.CSPFrameAncestorsMediastream.ValueBool()),
		CspFrameAncestorsFilesystem:              tools.BoolToString(d.CSPFrameAncestorsFilesystem.ValueBool()),
		CspFrameAncestorsNone:                    tools.BoolToString(d.CSPFrameAncestorsNone.ValueBool()),
		CspConnectSrcEnabled:                     tools.BoolToString(d.CSPConnectSrcEnabled.ValueBool()),
		CspConnectSrcHttpUrls:                    api.SelectedMapList(tools.SetToStringSlice(d.CSPConnectSrcHTTPUrls)),
		CspConnectSrcNone:                        tools.BoolToString(d.CSPConnectSrcNone.ValueBool()),
		CspWorkerSrcEnabled:                      tools.BoolToString(d.CSPWorkerSrcEnabled.ValueBool()),
		CspWorkerSrcDataUrls:                     tools.BoolToString(d.CSPWorkerSrcDataUrls.ValueBool()),
		CspWorkerSrcHttpUrls:                     api.SelectedMapList(tools.SetToStringSlice(d.CSPWorkerSrcHTTPUrls)),
		CspWorkerSrcInline:                       tools.BoolToString(d.CSPWorkerSrcInline.ValueBool()),
		CspWorkerSrcEval:                         tools.BoolToString(d.CSPWorkerSrcEval.ValueBool()),
		CspWorkerSrcSelf:                         tools.BoolToString(d.CSPWorkerSrcSelf.ValueBool()),
		CspWorkerSrcBlob:                         tools.BoolToString(d.CSPWorkerSrcBlob.ValueBool()),
		CspWorkerSrcFilesystem:                   tools.BoolToString(d.CSPWorkerSrcFilesystem.ValueBool()),
		CspWorkerSrcNone:                         tools.BoolToString(d.CSPWorkerSrcNone.ValueBool()),
		CspFormActionEnabled:                     tools.BoolToString(d.CSPFormActionEnabled.ValueBool()),
		CspFormActionDataUrls:                    tools.BoolToString(d.CSPFormActionDataUrls.ValueBool()),
		CspFormActionHttpUrls:                    api.SelectedMapList(tools.SetToStringSlice(d.CSPFormActionHTTPUrls)),
		CspFormActionInline:                      tools.BoolToString(d.CSPFormActionInline.ValueBool()),
		CspFormActionEval:                        tools.BoolToString(d.CSPFormActionEval.ValueBool()),
		CspFormActionSelf:                        tools.BoolToString(d.CSPFormActionSelf.ValueBool()),
		CspFormActionBlob:                        tools.BoolToString(d.CSPFormActionBlob.ValueBool()),
		CspFormActionMediastream:                 tools.BoolToString(d.CSPFormActionMediastream.ValueBool()),
		CspFormActionFilesystem:                  tools.BoolToString(d.CSPFormActionFilesystem.ValueBool()),
		CspFormActionNone:                        tools.BoolToString(d.CSPFormActionNone.ValueBool()),
	}, nil
}

func convertSecurityHeaderStructToSchema(d *nginx.SecurityHeader) (*securityHeaderResourceModel, error) {
	return &securityHeaderResourceModel{
		Description:                              types.StringValue(d.Description),
		Referrer:                                 types.StringValue(d.Referrer.String()),
		Xssprotection:                            types.StringValue(d.Xssprotection.String()),
		ContentTypeOptions:                       types.BoolValue(tools.StringToBool(d.ContentTypeOptions)),
		StrictTransportSecurityTime:              tools.StringToInt64Null(d.StrictTransportSecurityTime),
		StrictTransportSecurityIncludeSubdomains: types.BoolValue(tools.StringToBool(d.StrictTransportSecurityIncludeSubdomains)),
		StrictTransportSecurityPreload:           types.BoolValue(tools.StringToBool(d.StrictTransportSecurityPreload)),
		CSPEnabled:                               types.BoolValue(tools.StringToBool(d.EnableCsp)),
		CSPLogViolations:                         types.BoolValue(tools.StringToBool(d.CspLogViolations)),
		CSPReportOnly:                            types.BoolValue(tools.StringToBool(d.CspReportOnly)),
		CSPDefaultSrcEnabled:                     types.BoolValue(tools.StringToBool(d.CspDefaultSrcEnabled)),
		CSPDefaultSrcDataUrls:                    types.BoolValue(tools.StringToBool(d.CspDefaultSrcDataUrls)),
		CSPDefaultSrcHTTPUrls:                    tools.StringSliceToSet(d.CspDefaultSrcHttpUrls),
		CSPDefaultSrcInline:                      types.BoolValue(tools.StringToBool(d.CspDefaultSrcInline)),
		CSPDefaultSrcEval:                        types.BoolValue(tools.StringToBool(d.CspDefaultSrcEval)),
		CSPDefaultSrcSelf:                        types.BoolValue(tools.StringToBool(d.CspDefaultSrcSelf)),
		CSPDefaultSrcBlob:                        types.BoolValue(tools.StringToBool(d.CspDefaultSrcBlob)),
		CSPDefaultSrcMediastream:                 types.BoolValue(tools.StringToBool(d.CspDefaultSrcMediastream)),
		CSPDefaultSrcFilesystem:                  types.BoolValue(tools.StringToBool(d.CspDefaultSrcFilesystem)),
		CSPDefaultSrcNone:                        types.BoolValue(tools.StringToBool(d.CspDefaultSrcNone)),
		CSPScriptSrcEnabled:                      types.BoolValue(tools.StringToBool(d.CspScriptSrcEnabled)),
		CSPScriptSrcDataUrls:                     types.BoolValue(tools.StringToBool(d.CspScriptSrcDataUrls)),
		CSPScriptSrcHTTPUrls:                     tools.StringSliceToSet(d.CspScriptSrcHttpUrls),
		CSPScriptSrcInline:                       types.BoolValue(tools.StringToBool(d.CspScriptSrcInline)),
		CSPScriptSrcEval:                         types.BoolValue(tools.StringToBool(d.CspScriptSrcEval)),
		CSPScriptSrcSelf:                         types.BoolValue(tools.StringToBool(d.CspScriptSrcSelf)),
		CSPScriptSrcBlob:                         types.BoolValue(tools.StringToBool(d.CspScriptSrcBlob)),
		CSPScriptSrcMediastream:                  types.BoolValue(tools.StringToBool(d.CspScriptSrcMediastream)),
		CSPScriptSrcFilesystem:                   types.BoolValue(tools.StringToBool(d.CspScriptSrcFilesystem)),
		CSPScriptSrcNone:                         types.BoolValue(tools.StringToBool(d.CspScriptSrcNone)),
		CSPImgSrcEnabled:                         types.BoolValue(tools.StringToBool(d.CspImgSrcEnabled)),
		CSPImgSrcDataUrls:                        types.BoolValue(tools.StringToBool(d.CspImgSrcDataUrls)),
		CSPImgSrcHTTPUrls:                        tools.StringSliceToSet(d.CspImgSrcHttpUrls),
		CSPImgSrcInline:                          types.BoolValue(tools.StringToBool(d.CspImgSrcInline)),
		CSPImgSrcEval:                            types.BoolValue(tools.StringToBool(d.CspImgSrcEval)),
		CSPImgSrcSelf:                            types.BoolValue(tools.StringToBool(d.CspImgSrcSelf)),
		CSPImgSrcBlob:                            types.BoolValue(tools.StringToBool(d.CspImgSrcBlob)),
		CSPImgSrcMediastream:                     types.BoolValue(tools.StringToBool(d.CspImgSrcMediastream)),
		CSPImgSrcFilesystem:                      types.BoolValue(tools.StringToBool(d.CspImgSrcFilesystem)),
		CSPImgSrcNone:                            types.BoolValue(tools.StringToBool(d.CspImgSrcNone)),
		CSPStyleSrcEnabled:                       types.BoolValue(tools.StringToBool(d.CspStyleSrcEnabled)),
		CSPStyleSrcDataUrls:                      types.BoolValue(tools.StringToBool(d.CspStyleSrcDataUrls)),
		CSPStyleSrcHTTPUrls:                      tools.StringSliceToSet(d.CspStyleSrcHttpUrls),
		CSPStyleSrcInline:                        types.BoolValue(tools.StringToBool(d.CspStyleSrcInline)),
		CSPStyleSrcEval:                          types.BoolValue(tools.StringToBool(d.CspStyleSrcEval)),
		CSPStyleSrcSelf:                          types.BoolValue(tools.StringToBool(d.CspStyleSrcSelf)),
		CSPStyleSrcBlob:                          types.BoolValue(tools.StringToBool(d.CspStyleSrcBlob)),
		CSPStyleSrcMediastream:                   types.BoolValue(tools.StringToBool(d.CspStyleSrcMediastream)),
		CSPStyleSrcFilesystem:                    types.BoolValue(tools.StringToBool(d.CspStyleSrcFilesystem)),
		CSPStyleSrcNone:                          types.BoolValue(tools.StringToBool(d.CspStyleSrcNone)),
		CSPMediaSrcEnabled:                       types.BoolValue(tools.StringToBool(d.CspMediaSrcEnabled)),
		CSPMediaSrcDataUrls:                      types.BoolValue(tools.StringToBool(d.CspMediaSrcDataUrls)),
		CSPMediaSrcHTTPUrls:                      tools.StringSliceToSet(d.CspMediaSrcHttpUrls),
		CSPMediaSrcInline:                        types.BoolValue(tools.StringToBool(d.CspMediaSrcInline)),
		CSPMediaSrcEval:                          types.BoolValue(tools.StringToBool(d.CspMediaSrcEval)),
		CSPMediaSrcSelf:                          types.BoolValue(tools.StringToBool(d.CspMediaSrcSelf)),
		CSPMediaSrcBlob:                          types.BoolValue(tools.StringToBool(d.CspMediaSrcBlob)),
		CSPMediaSrcMediastream:                   types.BoolValue(tools.StringToBool(d.CspMediaSrcMediastream)),
		CSPMediaSrcFilesystem:                    types.BoolValue(tools.StringToBool(d.CspMediaSrcFilesystem)),
		CSPMediaSrcNone:                          types.BoolValue(tools.StringToBool(d.CspMediaSrcNone)),
		CSPFontSrcEnabled:                        types.BoolValue(tools.StringToBool(d.CspFontSrcEnabled)),
		CSPFontSrcDataUrls:                       types.BoolValue(tools.StringToBool(d.CspFontSrcDataUrls)),
		CSPFontSrcHTTPUrls:                       tools.StringSliceToSet(d.CspFontSrcHttpUrls),
		CSPFontSrcInline:                         types.BoolValue(tools.StringToBool(d.CspFontSrcInline)),
		CSPFontSrcEval:                           types.BoolValue(tools.StringToBool(d.CspFontSrcEval)),
		CSPFontSrcSelf:                           types.BoolValue(tools.StringToBool(d.CspFontSrcSelf)),
		CSPFontSrcBlob:                           types.BoolValue(tools.StringToBool(d.CspFontSrcBlob)),
		CSPFontSrcMediastream:                    types.BoolValue(tools.StringToBool(d.CspFontSrcMediastream)),
		CSPFontSrcFilesystem:                     types.BoolValue(tools.StringToBool(d.CspFontSrcFilesystem)),
		CSPFontSrcNone:                           types.BoolValue(tools.StringToBool(d.CspFontSrcNone)),
		CSPFrameSrcEnabled:                       types.BoolValue(tools.StringToBool(d.CspFrameSrcEnabled)),
		CSPFrameSrcDataUrls:                      types.BoolValue(tools.StringToBool(d.CspFrameSrcDataUrls)),
		CSPFrameSrcHTTPUrls:                      tools.StringSliceToSet(d.CspFrameSrcHttpUrls),
		CSPFrameSrcInline:                        types.BoolValue(tools.StringToBool(d.CspFrameSrcInline)),
		CSPFrameSrcEval:                          types.BoolValue(tools.StringToBool(d.CspFrameSrcEval)),
		CSPFrameSrcSelf:                          types.BoolValue(tools.StringToBool(d.CspFrameSrcSelf)),
		CSPFrameSrcBlob:                          types.BoolValue(tools.StringToBool(d.CspFrameSrcBlob)),
		CSPFrameSrcMediastream:                   types.BoolValue(tools.StringToBool(d.CspFrameSrcMediastream)),
		CSPFrameSrcFilesystem:                    types.BoolValue(tools.StringToBool(d.CspFrameSrcFilesystem)),
		CSPFrameSrcNone:                          types.BoolValue(tools.StringToBool(d.CspFrameSrcNone)),
		CSPFrameAncestorsEnabled:                 types.BoolValue(tools.StringToBool(d.CspFrameAncestorsEnabled)),
		CSPFrameAncestorsDataUrls:                types.BoolValue(tools.StringToBool(d.CspFrameAncestorsDataUrls)),
		CSPFrameAncestorsHTTPUrls:                tools.StringSliceToSet(d.CspFrameAncestorsHttpUrls),
		CSPFrameAncestorsSelf:                    types.BoolValue(tools.StringToBool(d.CspFrameAncestorsSelf)),
		CSPFrameAncestorsBlob:                    types.BoolValue(tools.StringToBool(d.CspFrameAncestorsBlob)),
		CSPFrameAncestorsMediastream:             types.BoolValue(tools.StringToBool(d.CspFrameAncestorsMediastream)),
		CSPFrameAncestorsFilesystem:              types.BoolValue(tools.StringToBool(d.CspFrameAncestorsFilesystem)),
		CSPFrameAncestorsNone:                    types.BoolValue(tools.StringToBool(d.CspFrameAncestorsNone)),
		CSPConnectSrcEnabled:                     types.BoolValue(tools.StringToBool(d.CspConnectSrcEnabled)),
		CSPConnectSrcHTTPUrls:                    tools.StringSliceToSet(d.CspConnectSrcHttpUrls),
		CSPConnectSrcNone:                        types.BoolValue(tools.StringToBool(d.CspConnectSrcNone)),
		CSPWorkerSrcEnabled:                      types.BoolValue(tools.StringToBool(d.CspWorkerSrcEnabled)),
		CSPWorkerSrcDataUrls:                     types.BoolValue(tools.StringToBool(d.CspWorkerSrcDataUrls)),
		CSPWorkerSrcHTTPUrls:                     tools.StringSliceToSet(d.CspWorkerSrcHttpUrls),
		CSPWorkerSrcInline:                       types.BoolValue(tools.StringToBool(d.CspWorkerSrcInline)),
		CSPWorkerSrcEval:                         types.BoolValue(tools.StringToBool(d.CspWorkerSrcEval)),
		CSPWorkerSrcSelf:                         types.BoolValue(tools.StringToBool(d.CspWorkerSrcSelf)),
		CSPWorkerSrcBlob:                         types.BoolValue(tools.StringToBool(d.CspWorkerSrcBlob)),
		CSPWorkerSrcFilesystem:                   types.BoolValue(tools.StringToBool(d.CspWorkerSrcFilesystem)),
		CSPWorkerSrcNone:                         types.BoolValue(tools.StringToBool(d.CspWorkerSrcNone)),
		CSPFormActionEnabled:                     types.BoolValue(tools.StringToBool(d.CspFormActionEnabled)),
		CSPFormActionDataUrls:                    types.BoolValue(tools.StringToBool(d.CspFormActionDataUrls)),
		CSPFormActionHTTPUrls:                    tools.StringSliceToSet(d.CspFormActionHttpUrls),
		CSPFormActionInline:                      types.BoolValue(tools.StringToBool(d.CspFormActionInline)),
		CSPFormActionEval:                        types.BoolValue(tools.StringToBool(d.CspFormActionEval)),
		CSPFormActionSelf:                        types.BoolValue(tools.StringToBool(d.CspFormActionSelf)),
		CSPFormActionBlob:                        types.BoolValue(tools.StringToBool(d.CspFormActionBlob)),
		CSPFormActionMediastream:                 types.BoolValue(tools.StringToBool(d.CspFormActionMediastream)),
		CSPFormActionFilesystem:                  types.BoolValue(tools.StringToBool(d.CspFormActionFilesystem)),
		CSPFormActionNone:                        types.BoolValue(tools.StringToBool(d.CspFormActionNone)),
	}, nil
}
