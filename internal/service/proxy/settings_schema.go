package proxy

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/proxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "web_proxy_settings"

type settingsResourceModel struct {
	Enabled                        types.Bool   `tfsdk:"enabled"`
	ErrorPages                     types.String `tfsdk:"error_pages"`
	ICPPort                        types.Int64  `tfsdk:"icp_port"`
	AccessLogEnabled               types.Bool   `tfsdk:"access_log_enabled"`
	StoreLogEnabled                types.Bool   `tfsdk:"store_log_enabled"`
	AccessLogIgnoreHosts           types.Set    `tfsdk:"access_log_ignore_hosts"`
	AccessLogTarget                types.String `tfsdk:"access_log_target"`
	AlternateDNSServers            types.Set    `tfsdk:"alternate_dns_servers"`
	ForwardedForHandling           types.String `tfsdk:"forwarded_for_handling"`
	URIWhitespaceHandling          types.String `tfsdk:"uri_whitespace_handling"`
	PingerEnabled                  types.Bool   `tfsdk:"pinger_enabled"`
	ViaHeader                      types.Bool   `tfsdk:"via_header"`
	SuppressVersion                types.Bool   `tfsdk:"suppress_version"`
	ConnectTimeout                 types.Int64  `tfsdk:"connect_timeout"`
	VisibleEmail                   types.String `tfsdk:"visible_email"`
	VisibleHostname                types.String `tfsdk:"visible_hostname"`
	CacheEnabled                   types.Bool   `tfsdk:"cache_enabled"`
	CacheDirectory                 types.String `tfsdk:"cache_directory"`
	CacheMemorySize                types.Int64  `tfsdk:"cache_memory_size"`
	CacheMaximumObjectSize         types.Int64  `tfsdk:"cache_maximum_object_size"`
	CacheMaximumObjectSizeInMemory types.Int64  `tfsdk:"cache_maximum_object_size_in_memory"`
	CacheMemoryMode                types.String `tfsdk:"cache_memory_mode"`
	CacheSize                      types.Int64  `tfsdk:"cache_size"`
	CacheSwapTimeout               types.Int64  `tfsdk:"cache_swap_timeout"`
	CacheMaxSwapRate               types.Int64  `tfsdk:"cache_max_swap_rate"`
	CacheSlotSize                  types.Int64  `tfsdk:"cache_slot_size"`
	CacheLinuxPackages             types.Bool   `tfsdk:"cache_linux_packages"`
	CacheWindowsUpdates            types.Bool   `tfsdk:"cache_windows_updates"`
	TrafficEnabled                 types.Bool   `tfsdk:"traffic_enabled"`
	TrafficMaxDownloadSize         types.Int64  `tfsdk:"traffic_max_download_size"`
	TrafficMaxUploadSize           types.Int64  `tfsdk:"traffic_max_upload_size"`
	TrafficOverallBandwidth        types.Int64  `tfsdk:"traffic_overall_bandwidth"`
	TrafficPerHostBandwidth        types.Int64  `tfsdk:"traffic_per_host_bandwidth"`
	ParentProxyEnabled             types.Bool   `tfsdk:"parent_proxy_enabled"`
	ParentProxyHost                types.String `tfsdk:"parent_proxy_host"`
	ParentProxyAuthEnabled         types.Bool   `tfsdk:"parent_proxy_auth_enabled"`
	ParentProxyUsername            types.String `tfsdk:"parent_proxy_username"`
	ParentProxyPassword            types.String `tfsdk:"parent_proxy_password"`
	ParentProxyPort                types.Int64  `tfsdk:"parent_proxy_port"`
	ParentProxyLocalDomains        types.Set    `tfsdk:"parent_proxy_local_domains"`
	ParentProxyLocalIPs            types.Set    `tfsdk:"parent_proxy_local_ips"`
	ForwardInterfaces              types.Set    `tfsdk:"forward_interfaces"`
	ForwardPort                    types.Int64  `tfsdk:"forward_port"`
	ForwardSSLBumpPort             types.Int64  `tfsdk:"forward_ssl_bump_port"`
	ForwardSSLInspection           types.Bool   `tfsdk:"forward_ssl_inspection"`
	ForwardSSLSNIOnly              types.Bool   `tfsdk:"forward_ssl_sni_only"`
	ForwardSSLCA                   types.String `tfsdk:"forward_ssl_ca"`
	ForwardSSLNoBumpSites          types.Set    `tfsdk:"forward_ssl_no_bump_sites"`
	ForwardWorkers                 types.Int64  `tfsdk:"forward_workers"`
	ForwardSSLCacheSize            types.Int64  `tfsdk:"forward_ssl_cache_size"`
	ForwardSSLCertWorkers          types.Int64  `tfsdk:"forward_ssl_cert_workers"`
	SNMPEnabled                    types.Bool   `tfsdk:"snmp_enabled"`
	SNMPPort                       types.Int64  `tfsdk:"snmp_port"`
	SNMPPassword                   types.String `tfsdk:"snmp_password"`
	FTPInterfaces                  types.Set    `tfsdk:"ftp_interfaces"`
	FTPPort                        types.Int64  `tfsdk:"ftp_port"`
	FTPTransparentMode             types.Bool   `tfsdk:"ftp_transparent_mode"`
	ForwardAllowInterfaceSubnets   types.Bool   `tfsdk:"forward_allow_interface_subnets"`
	ForwardTransparentMode         types.Bool   `tfsdk:"forward_transparent_mode"`
	ACLAllowedSubnets              types.Set    `tfsdk:"acl_allowed_subnets"`
	ACLUnrestricted                types.Set    `tfsdk:"acl_unrestricted"`
	ACLBannedHosts                 types.Set    `tfsdk:"acl_banned_hosts"`
	ACLWhitelistBannedHosts        types.Bool   `tfsdk:"acl_whitelist_banned_hosts"`
	ACLWhitelist                   types.Set    `tfsdk:"acl_whitelist"`
	ACLBlacklist                   types.Set    `tfsdk:"acl_blacklist"`
	ACLBlockedBrowsers             types.Set    `tfsdk:"acl_blocked_browsers"`
	ACLBlockedMimeTypes            types.Set    `tfsdk:"acl_blocked_mime_types"`
	ACLGoogleAppsDomain            types.String `tfsdk:"acl_google_apps_domain"`
	ACLYoutubeFilter               types.String `tfsdk:"acl_youtube_filter"`
	ACLSafePorts                   types.Set    `tfsdk:"acl_safe_ports"`
	ACLSSLPorts                    types.Set    `tfsdk:"acl_ssl_ports"`
	ICAPEnabled                    types.Bool   `tfsdk:"icap_enabled"`
	ICAPRequestURL                 types.String `tfsdk:"icap_request_url"`
	ICAPResponseURL                types.String `tfsdk:"icap_response_url"`
	ICAPSendClientIP               types.Bool   `tfsdk:"icap_send_client_ip"`
	ICAPSendUsername               types.Bool   `tfsdk:"icap_send_username"`
	ICAPEncodeUsername             types.Bool   `tfsdk:"icap_encode_username"`
	ICAPUsernameHeader             types.String `tfsdk:"icap_username_header"`
	ICAPPreviewEnabled             types.Bool   `tfsdk:"icap_preview_enabled"`
	ICAPPreviewSize                types.Int64  `tfsdk:"icap_preview_size"`
	ICAPOptionsTTL                 types.Int64  `tfsdk:"icap_options_ttl"`
	ICAPExclude                    types.Set    `tfsdk:"icap_exclude"`
	AuthMethods                    types.Set    `tfsdk:"auth_methods"`
	AuthEnforceGroups              types.Set    `tfsdk:"auth_enforce_groups"`
	AuthPrompt                     types.String `tfsdk:"auth_prompt"`
	AuthCredentialsTTL             types.Int64  `tfsdk:"auth_credentials_ttl"`
	AuthProcesses                  types.Int64  `tfsdk:"auth_processes"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Web proxy (Squid) settings (Services > Web Proxy > Administration): the General Proxy and Forward Proxy tabs. Requires the `os-squid` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":                             tools.KeepBool("Enable or disable the proxy service."),
			"error_pages":                         tools.KeepString("The proxy error pages can be altered: `opnsense` uses the OPNsense layout, empty uses the standard Squid layout for the selected language, `custom` uses the template uploaded in the GUI. One of `\"\"`, `opnsense`, `custom`.", stringvalidator.OneOf("", "opnsense", "custom")),
			"icp_port":                            tools.KeepInt("The port number where Squid sends and receives ICP queries to and from neighbor caches. Leave blank to disable (default). The standard UDP port for ICP is 3130. `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 65535))),
			"access_log_enabled":                  tools.KeepBool("Enable access logging."),
			"store_log_enabled":                   tools.KeepBool("Enable store logging."),
			"access_log_ignore_hosts":             tools.KeepSet("Type subnets/addresses you want to ignore for the access.log."),
			"access_log_target":                   tools.KeepString("Send log data to the selected target. When syslog is selected, facility local 4 will be used to send messages of info level for these logs. Empty means a plain file. One of `\"\"`, `file_extendend`, `file_json`, `syslog`, `syslog_json`.", stringvalidator.OneOf("", "file_extendend", "file_json", "syslog", "syslog_json")),
			"alternate_dns_servers":               tools.KeepSet("Type IPs of alternative DNS servers you like to use."),
			"forwarded_for_handling":              tools.KeepString("Select what to do with the X-Forwarded-For header: `on` appends the client's IP address, `off` sets the header to unknown, `transparent` leaves it unaltered, `delete` removes it, `truncate` replaces all with the client's IP. Empty keeps the Squid default. One of `\"\"`, `on`, `off`, `transparent`, `delete`, `truncate`.", stringvalidator.OneOf("", "on", "off", "transparent", "delete", "truncate")),
			"uri_whitespace_handling":             tools.KeepString("Select what to do with URI that contain whitespaces. The current Squid implementation of encode and chop violates RFC2616 by not using a 301 redirect after altering the URL. Empty keeps the Squid default. One of `\"\"`, `strip`, `deny`, `allow`, `encode`, `chop`.", stringvalidator.OneOf("", "strip", "deny", "allow", "encode", "chop")),
			"pinger_enabled":                      tools.KeepBool("Toggles the Squid pinger service. This service is used in the selection of the best parent proxy."),
			"via_header":                          tools.KeepBool("Include a Via header in requests and replies as required by RFC2616."),
			"suppress_version":                    tools.KeepBool("Suppress Squid version string info in HTTP headers and HTML error pages."),
			"connect_timeout":                     tools.KeepInt("This can help you when having connection issues with IPv6 enabled servers. Set a value in seconds. `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 120))),
			"visible_email":                       tools.KeepString("This is the email address displayed in error messages to the users."),
			"visible_hostname":                    tools.KeepString("This is the hostname to be displayed in proxy server error messages."),
			"cache_enabled":                       tools.KeepBool("Enable or disable the local cache. Only UFS directory cache type is supported. Do not enable on embedded systems with SD or CF cards as this will wear down your drive."),
			"cache_directory":                     tools.KeepString("Enter the directory location for the local cache (default is /var/squid/cache)."),
			"cache_memory_size":                   tools.KeepInt("Enter the cache memory size to use, in megabytes, or zero to disable completely.", int64validator.AtLeast(0)),
			"cache_maximum_object_size":           tools.KeepInt("Set the maximum object size (default 4MB when left empty). `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 99999))),
			"cache_maximum_object_size_in_memory": tools.KeepInt("Set the maximum object size in memory (default 512KB when left empty). `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 99999))),
			"cache_memory_mode":                   tools.KeepString("Controls which objects to keep in the memory cache: `always` keeps the most recently fetched objects (the Squid default), `disk` keeps only disk cache hits, `network` keeps only objects fetched from the network. Empty keeps the Squid default. One of `\"\"`, `always`, `disk`, `network`.", stringvalidator.OneOf("", "always", "disk", "network")),
			"cache_size":                          tools.KeepInt("Enter the storage size for the local cache, in megabytes.", int64validator.AtLeast(1)),
			"cache_swap_timeout":                  tools.KeepInt("Prevents Squid from reading/writing to disk if the operation exceeds the specified time limit in milliseconds (0 or empty disables it). `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(0))),
			"cache_max_swap_rate":                 tools.KeepInt("Limits disk access by setting a maximum I/O rate in swaps per second (0 or empty disables it). `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(0))),
			"cache_slot_size":                     tools.KeepInt("Defines the size, in bytes, of a database record used to store cached responses. Value should be a multiple of the OS I/O page size (16384 when left empty). `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(4096))),
			"cache_linux_packages":                tools.KeepBool("Enable or disable the caching of packages for linux distributions. This makes sense if you have multiple servers in your network and do not host your own package mirror. This will reduce internet traffic usage but increase disk access."),
			"cache_windows_updates":               tools.KeepBool("Enable or disable the caching of Windows updates. This makes sense if you don't have a WSUS server. If you can setup a WSUS server, this solution should be preferred."),
			"traffic_enabled":                     tools.KeepBool("Enable or disable traffic management."),
			"traffic_max_download_size":           tools.KeepInt("Enter the maximum size for downloads in kilobytes (leave empty to disable). `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(1))),
			"traffic_max_upload_size":             tools.KeepInt("Enter the maximum size for uploads in kilobytes (leave empty to disable). `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(1))),
			"traffic_overall_bandwidth":           tools.KeepInt("Enter the allowed overall bandwidth in kilobits per second (leave empty to disable). `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(1))),
			"traffic_per_host_bandwidth":          tools.KeepInt("Enter the allowed per host bandwidth in kilobits per second (leave empty to disable). `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(1))),
			"parent_proxy_enabled":                tools.KeepBool("Enable parent proxy feature."),
			"parent_proxy_host":                   tools.KeepString("Parent proxy IP address or hostname."),
			"parent_proxy_auth_enabled":           tools.KeepBool("Enable authentication against the parent proxy."),
			"parent_proxy_username":               tools.KeepString("Set a username if parent proxy requires authentication."),
			"parent_proxy_password":               tools.Sensitive(tools.KeepString("Set a password if parent proxy requires authentication. OPNsense stores it in plain text and returns it from the API.")),
			"parent_proxy_port":                   tools.KeepInt("Parent proxy port. `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 65535))),
			"parent_proxy_local_domains":          tools.KeepSet("List of domains not to be sent via parent proxy."),
			"parent_proxy_local_ips":              tools.KeepSet("List of IP addresses not to be sent via parent proxy."),
			"forward_interfaces":                  tools.KeepSet("Select interface(s) the proxy will bind to. Interface identifiers such as `lan` or `lo0`; only interfaces with a static address are offered."),
			"forward_port":                        tools.KeepInt("The port the proxy service will listen to.", int64validator.Between(1, 65535)),
			"forward_ssl_bump_port":               tools.KeepInt("The port the ssl proxy service will listen to.", int64validator.Between(1, 65535)),
			"forward_ssl_inspection":              tools.KeepBool("Enable SSL inspection mode, which allows to log HTTPS connections information, such as requested URL and/or make the proxy act as a man in the middle between the internet and your clients. Be aware of the security implications before enabling this option. If you plan to use transparent HTTPS mode, you need nat rules to reflect your traffic."),
			"forward_ssl_sni_only":                tools.KeepBool("Do not decode and/or filter SSL content, only log requested domains and IP addresses. Some old servers may not provide SNI, so their addresses will not be indicated."),
			"forward_ssl_ca":                      tools.KeepString("Select a certificate authority to use. The `ref_id` of an `opnsense_trust_ca`."),
			"forward_ssl_no_bump_sites":           tools.KeepSet("Create a list of sites which may not be inspected, for example bank sites. Prefix the domain with a . to accept all subdomains (e.g. .google.com)."),
			"forward_workers":                     tools.KeepInt("Start N main Squid process daemons (i.e., SMP mode). Requires Restart. `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 100))),
			"forward_ssl_cache_size":              tools.KeepInt("Enter the maximum size (in MB) to use for SSL certificates.", int64validator.Between(1, 65535)),
			"forward_ssl_cert_workers":            tools.KeepInt("Enter the number of ssl certificate workers to use (sslcrtd_children).", int64validator.Between(1, 32)),
			"snmp_enabled":                        tools.KeepBool("Enable or disable the squid SNMP Agent."),
			"snmp_port":                           tools.KeepInt("The port number where Squid listens for SNMP requests. To enable SNMP support set this to a suitable port number. Port number 3401 is often used for the Squid SNMP agent.", int64validator.Between(1, 65535)),
			"snmp_password":                       tools.Sensitive(tools.KeepString("The password for access to SNMP agent. OPNsense stores it in plain text and returns it from the API.")),
			"ftp_interfaces":                      tools.KeepSet("Select interface(s) the ftp proxy will bind to. Interface identifiers such as `lan`."),
			"ftp_port":                            tools.KeepInt("The port the proxy service will listen to.", int64validator.Between(1, 65535)),
			"ftp_transparent_mode":                tools.KeepBool("Enable transparent ftp proxy mode to forward all requests for destination port 21 to the proxy server without any additional configuration."),
			"forward_allow_interface_subnets":     tools.KeepBool("When enabled the subnets of the selected interfaces will be added to the allow access list."),
			"forward_transparent_mode":            tools.KeepBool("Enable transparent proxy mode. You will need a firewall rule to forward traffic from the firewall to the proxy server. You may leave the proxy interfaces empty, but remember to set a valid ACL in that case."),
			"acl_allowed_subnets":                 tools.KeepSet("Type subnets you want to allow access to the proxy server."),
			"acl_unrestricted":                    tools.KeepSet("Type IP addresses you want to allow access to the proxy server."),
			"acl_banned_hosts":                    tools.KeepSet("Type IP addresses you want to deny access to the proxy server."),
			"acl_whitelist_banned_hosts":          tools.KeepBool("Allows banned hosts to access domains listed in whitelist."),
			"acl_whitelist":                       tools.KeepSet("Whitelist destination domains. You may use a regular expression. Examples: `mydomain.com` matches on `*.mydomain.com`; `^https?:\\/\\/([a-zA-Z]+)\\.mydomain\\.` matches on `http(s)://textONLY.mydomain.*`."),
			"acl_blacklist":                       tools.KeepSet("Blacklist destination domains. You may use a regular expression. Examples: `mydomain.com` matches on `*.mydomain.com`; `^https?:\\/\\/([a-zA-Z]+)\\.mydomain\\.` matches on `http(s)://textONLY.mydomain.*`."),
			"acl_blocked_browsers":                tools.KeepSet("Block user-agents. You may use a regular expression. Examples: `^(.)+Macintosh(.)+Firefox/37\\.0` matches on the Macintosh version of Firefox revision 37.0; `^Mozilla` matches on all Mozilla based browsers."),
			"acl_blocked_mime_types":              tools.KeepSet("Block specific MIME type reply. You may use a regular expression. Examples: `video/flv` matches on Flash Video; `application/x-javascript` matches on javascripts."),
			"acl_google_apps_domain":              tools.KeepString("Insert here the domain that will be allowed to use Google GSuite. All accounts that are not in this domain will be blocked to use it."),
			"acl_youtube_filter":                  tools.KeepString("Select the Youtube filter level. Empty means no filter. One of `\"\"`, `strict`, `moderate`.", stringvalidator.OneOf("", "strict", "moderate")),
			"acl_safe_ports":                      tools.KeepSet("Allowed destination TCP ports, you may use ranges (ex. 222-226) and add comments with colon (ex. 22:ssh)."),
			"acl_ssl_ports":                       tools.KeepSet("Allowed destination SSL ports, you may use ranges (ex. 222-226) and add comments with colon (ex. 22:ssh)."),
			"icap_enabled":                        tools.KeepBool("If this checkbox is checked, you can use an ICAP server to filter or replace content."),
			"icap_request_url":                    tools.KeepString("Enter the url where the REQMOD requests should be sent to."),
			"icap_response_url":                   tools.KeepString("Enter the url where the RESPMOD requests should be sent to."),
			"icap_send_client_ip":                 tools.KeepBool("If you enable this option, the client IP address will be sent to the ICAP server. This can be useful if you want to filter traffic based on IP addresses."),
			"icap_send_username":                  tools.KeepBool("If you enable this option, the username of the client will be sent to the ICAP server. This can be useful if you want to filter traffic based on usernames. Authentication is required to use usernames."),
			"icap_encode_username":                tools.KeepBool("Use this option if your usernames need to be encoded."),
			"icap_username_header":                tools.KeepString("The header which should be used to send the username to the ICAP server."),
			"icap_preview_enabled":                tools.KeepBool("If you use previews, only a part of the data is sent to the ICAP server. Setting this option can improve the performance."),
			"icap_preview_size":                   tools.KeepInt("Enter the size of the preview which is sent to the ICAP server."),
			"icap_options_ttl":                    tools.KeepInt("Default options TTL, in seconds."),
			"icap_exclude":                        tools.KeepSet("Exclusion list destination domains. You may use a regular expression. Examples: `mydomain.com` matches on `*.mydomain.com`; `https://([a-zA-Z]+)\\.mydomain\\.` matches on `http(s)://textONLY.mydomain.*`."),
			"auth_methods":                        tools.KeepSet("Select Authentication method: authentication server names such as `Local Database`."),
			"auth_enforce_groups":                 tools.KeepSet("Restrict access to users in the selected (local) groups, by group ID (`1999` is `admins`). Users (or vouchers) which aren't administered locally will be denied when using this option."),
			"auth_prompt":                         tools.KeepString("The prompt will be displayed in the authentication request window."),
			"auth_credentials_ttl":                tools.KeepInt("This specifies for how long (in hours) the proxy server assumes an externally validated username and password combination is valid (Time To Live). When the TTL expires, the user will be prompted for credentials again. `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(1))),
			"auth_processes":                      tools.KeepInt("The total number of authenticator processes to spawn. `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(1))),
			"id":                                  schema.StringAttribute{MarkdownDescription: "Always `" + settingsID + "`.", Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*proxy.Settings, error) {
	return &proxy.Settings{
		General: proxy.SettingsGeneral{
			Enabled:    tools.BoolToString(d.Enabled.ValueBool()),
			ErrorPages: api.SelectedMap(d.ErrorPages.ValueString()),
			IcpPort:    tools.Int64ToStringNegative(d.ICPPort.ValueInt64()),
			Logging: proxy.SettingsGeneralLogging{
				Enable: proxy.SettingsGeneralLoggingEnable{
					AccessLog: tools.BoolToString(d.AccessLogEnabled.ValueBool()),
					StoreLog:  tools.BoolToString(d.StoreLogEnabled.ValueBool()),
				},
				IgnoreLogACL: api.SelectedMapList(tools.SetToStringSlice(d.AccessLogIgnoreHosts)),
				Target:       api.SelectedMap(d.AccessLogTarget.ValueString()),
			},
			AlternateDNSservers:   api.SelectedMapList(tools.SetToStringSlice(d.AlternateDNSServers)),
			ForwardedForHandling:  api.SelectedMap(d.ForwardedForHandling.ValueString()),
			UriWhitespaceHandling: api.SelectedMap(d.URIWhitespaceHandling.ValueString()),
			EnablePinger:          tools.BoolToString(d.PingerEnabled.ValueBool()),
			UseViaHeader:          tools.BoolToString(d.ViaHeader.ValueBool()),
			SuppressVersion:       tools.BoolToString(d.SuppressVersion.ValueBool()),
			Connecttimeout:        tools.Int64ToStringNegative(d.ConnectTimeout.ValueInt64()),
			VisibleEmail:          d.VisibleEmail.ValueString(),
			VisibleHostname:       d.VisibleHostname.ValueString(),
			Cache: proxy.SettingsGeneralCache{
				Local: proxy.SettingsGeneralCacheLocal{
					Enabled:                   tools.BoolToString(d.CacheEnabled.ValueBool()),
					Directory:                 d.CacheDirectory.ValueString(),
					CacheMem:                  tools.Int64ToStringNegative(d.CacheMemorySize.ValueInt64()),
					MaximumObjectSize:         tools.Int64ToStringNegative(d.CacheMaximumObjectSize.ValueInt64()),
					MaximumObjectSizeInMemory: tools.Int64ToStringNegative(d.CacheMaximumObjectSizeInMemory.ValueInt64()),
					MemoryCacheMode:           api.SelectedMap(d.CacheMemoryMode.ValueString()),
					Size:                      tools.Int64ToStringNegative(d.CacheSize.ValueInt64()),
					SwapTimeout:               tools.Int64ToStringNegative(d.CacheSwapTimeout.ValueInt64()),
					MaxSwapRate:               tools.Int64ToStringNegative(d.CacheMaxSwapRate.ValueInt64()),
					SlotSize:                  tools.Int64ToStringNegative(d.CacheSlotSize.ValueInt64()),
					CacheLinuxPackages:        tools.BoolToString(d.CacheLinuxPackages.ValueBool()),
					CacheWindowsUpdates:       tools.BoolToString(d.CacheWindowsUpdates.ValueBool()),
				},
			},
			Traffic: proxy.SettingsGeneralTraffic{
				Enabled:                    tools.BoolToString(d.TrafficEnabled.ValueBool()),
				MaxDownloadSize:            tools.Int64ToStringNegative(d.TrafficMaxDownloadSize.ValueInt64()),
				MaxUploadSize:              tools.Int64ToStringNegative(d.TrafficMaxUploadSize.ValueInt64()),
				OverallBandwidthTrotteling: tools.Int64ToStringNegative(d.TrafficOverallBandwidth.ValueInt64()),
				PerHostTrotteling:          tools.Int64ToStringNegative(d.TrafficPerHostBandwidth.ValueInt64()),
			},
			Parentproxy: proxy.SettingsGeneralParentproxy{
				Enabled:      tools.BoolToString(d.ParentProxyEnabled.ValueBool()),
				Host:         d.ParentProxyHost.ValueString(),
				Enableauth:   tools.BoolToString(d.ParentProxyAuthEnabled.ValueBool()),
				User:         d.ParentProxyUsername.ValueString(),
				Password:     d.ParentProxyPassword.ValueString(),
				Port:         tools.Int64ToStringNegative(d.ParentProxyPort.ValueInt64()),
				Localdomains: api.SelectedMapList(tools.SetToStringSlice(d.ParentProxyLocalDomains)),
				Localips:     api.SelectedMapList(tools.SetToStringSlice(d.ParentProxyLocalIPs)),
			},
		},
		Forward: proxy.SettingsForward{
			Interfaces:                api.SelectedMapList(tools.SetToStringSlice(d.ForwardInterfaces)),
			Port:                      tools.Int64ToStringNegative(d.ForwardPort.ValueInt64()),
			Sslbumpport:               tools.Int64ToStringNegative(d.ForwardSSLBumpPort.ValueInt64()),
			Sslbump:                   tools.BoolToString(d.ForwardSSLInspection.ValueBool()),
			Sslurlonly:                tools.BoolToString(d.ForwardSSLSNIOnly.ValueBool()),
			Sslcertificate:            api.SelectedMap(d.ForwardSSLCA.ValueString()),
			Sslnobumpsites:            api.SelectedMapList(tools.SetToStringSlice(d.ForwardSSLNoBumpSites)),
			Workers:                   tools.Int64ToStringNegative(d.ForwardWorkers.ValueInt64()),
			SslCrtdStorageMaxSize:     tools.Int64ToStringNegative(d.ForwardSSLCacheSize.ValueInt64()),
			SslcrtdChildren:           tools.Int64ToStringNegative(d.ForwardSSLCertWorkers.ValueInt64()),
			SnmpEnable:                tools.BoolToString(d.SNMPEnabled.ValueBool()),
			SnmpPort:                  tools.Int64ToStringNegative(d.SNMPPort.ValueInt64()),
			SnmpPassword:              d.SNMPPassword.ValueString(),
			FtpInterfaces:             api.SelectedMapList(tools.SetToStringSlice(d.FTPInterfaces)),
			FtpPort:                   tools.Int64ToStringNegative(d.FTPPort.ValueInt64()),
			FtpTransparentMode:        tools.BoolToString(d.FTPTransparentMode.ValueBool()),
			AddACLforInterfaceSubnets: tools.BoolToString(d.ForwardAllowInterfaceSubnets.ValueBool()),
			TransparentMode:           tools.BoolToString(d.ForwardTransparentMode.ValueBool()),
			ACL: proxy.SettingsForwardACL{
				AllowedSubnets:            api.SelectedMapList(tools.SetToStringSlice(d.ACLAllowedSubnets)),
				Unrestricted:              api.SelectedMapList(tools.SetToStringSlice(d.ACLUnrestricted)),
				BannedHosts:               api.SelectedMapList(tools.SetToStringSlice(d.ACLBannedHosts)),
				AllowWhitelistBannedHosts: tools.BoolToString(d.ACLWhitelistBannedHosts.ValueBool()),
				WhiteList:                 api.SelectedMapList(tools.SetToStringSlice(d.ACLWhitelist)),
				BlackList:                 api.SelectedMapList(tools.SetToStringSlice(d.ACLBlacklist)),
				Browser:                   api.SelectedMapList(tools.SetToStringSlice(d.ACLBlockedBrowsers)),
				MimeType:                  api.SelectedMapList(tools.SetToStringSlice(d.ACLBlockedMimeTypes)),
				Googleapps:                d.ACLGoogleAppsDomain.ValueString(),
				Youtube:                   api.SelectedMap(d.ACLYoutubeFilter.ValueString()),
				SafePorts:                 api.SelectedMapList(tools.SetToStringSlice(d.ACLSafePorts)),
				SslPorts:                  api.SelectedMapList(tools.SetToStringSlice(d.ACLSSLPorts)),
			},
			ICAP: proxy.SettingsForwardICAP{
				Enable:         tools.BoolToString(d.ICAPEnabled.ValueBool()),
				RequestURL:     d.ICAPRequestURL.ValueString(),
				ResponseURL:    d.ICAPResponseURL.ValueString(),
				SendClientIP:   tools.BoolToString(d.ICAPSendClientIP.ValueBool()),
				SendUsername:   tools.BoolToString(d.ICAPSendUsername.ValueBool()),
				EncodeUsername: tools.BoolToString(d.ICAPEncodeUsername.ValueBool()),
				UsernameHeader: d.ICAPUsernameHeader.ValueString(),
				EnablePreview:  tools.BoolToString(d.ICAPPreviewEnabled.ValueBool()),
				PreviewSize:    tools.Int64ToStringNegative(d.ICAPPreviewSize.ValueInt64()),
				OptionsTTL:     tools.Int64ToStringNegative(d.ICAPOptionsTTL.ValueInt64()),
				Exclude:        api.SelectedMapList(tools.SetToStringSlice(d.ICAPExclude)),
			},
			Authentication: proxy.SettingsForwardAuthentication{
				Method:           api.SelectedMapList(tools.SetToStringSlice(d.AuthMethods)),
				AuthEnforceGroup: api.SelectedMapList(tools.SetToStringSlice(d.AuthEnforceGroups)),
				Realm:            d.AuthPrompt.ValueString(),
				Credentialsttl:   tools.Int64ToStringNegative(d.AuthCredentialsTTL.ValueInt64()),
				Children:         tools.Int64ToStringNegative(d.AuthProcesses.ValueInt64()),
			},
		},
	}, nil
}

func convertSettingsStructToSchema(d *proxy.Settings) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:                        types.BoolValue(tools.StringToBool(d.General.Enabled)),
		ErrorPages:                     types.StringValue(string(d.General.ErrorPages)),
		ICPPort:                        types.Int64Value(tools.StringToInt64(d.General.IcpPort)),
		AccessLogEnabled:               types.BoolValue(tools.StringToBool(d.General.Logging.Enable.AccessLog)),
		StoreLogEnabled:                types.BoolValue(tools.StringToBool(d.General.Logging.Enable.StoreLog)),
		AccessLogIgnoreHosts:           tools.StringSliceToSet(d.General.Logging.IgnoreLogACL),
		AccessLogTarget:                types.StringValue(string(d.General.Logging.Target)),
		AlternateDNSServers:            tools.StringSliceToSet(d.General.AlternateDNSservers),
		ForwardedForHandling:           types.StringValue(string(d.General.ForwardedForHandling)),
		URIWhitespaceHandling:          types.StringValue(string(d.General.UriWhitespaceHandling)),
		PingerEnabled:                  types.BoolValue(tools.StringToBool(d.General.EnablePinger)),
		ViaHeader:                      types.BoolValue(tools.StringToBool(d.General.UseViaHeader)),
		SuppressVersion:                types.BoolValue(tools.StringToBool(d.General.SuppressVersion)),
		ConnectTimeout:                 types.Int64Value(tools.StringToInt64(d.General.Connecttimeout)),
		VisibleEmail:                   types.StringValue(d.General.VisibleEmail),
		VisibleHostname:                types.StringValue(d.General.VisibleHostname),
		CacheEnabled:                   types.BoolValue(tools.StringToBool(d.General.Cache.Local.Enabled)),
		CacheDirectory:                 types.StringValue(d.General.Cache.Local.Directory),
		CacheMemorySize:                types.Int64Value(tools.StringToInt64(d.General.Cache.Local.CacheMem)),
		CacheMaximumObjectSize:         types.Int64Value(tools.StringToInt64(d.General.Cache.Local.MaximumObjectSize)),
		CacheMaximumObjectSizeInMemory: types.Int64Value(tools.StringToInt64(d.General.Cache.Local.MaximumObjectSizeInMemory)),
		CacheMemoryMode:                types.StringValue(string(d.General.Cache.Local.MemoryCacheMode)),
		CacheSize:                      types.Int64Value(tools.StringToInt64(d.General.Cache.Local.Size)),
		CacheSwapTimeout:               types.Int64Value(tools.StringToInt64(d.General.Cache.Local.SwapTimeout)),
		CacheMaxSwapRate:               types.Int64Value(tools.StringToInt64(d.General.Cache.Local.MaxSwapRate)),
		CacheSlotSize:                  types.Int64Value(tools.StringToInt64(d.General.Cache.Local.SlotSize)),
		CacheLinuxPackages:             types.BoolValue(tools.StringToBool(d.General.Cache.Local.CacheLinuxPackages)),
		CacheWindowsUpdates:            types.BoolValue(tools.StringToBool(d.General.Cache.Local.CacheWindowsUpdates)),
		TrafficEnabled:                 types.BoolValue(tools.StringToBool(d.General.Traffic.Enabled)),
		TrafficMaxDownloadSize:         types.Int64Value(tools.StringToInt64(d.General.Traffic.MaxDownloadSize)),
		TrafficMaxUploadSize:           types.Int64Value(tools.StringToInt64(d.General.Traffic.MaxUploadSize)),
		TrafficOverallBandwidth:        types.Int64Value(tools.StringToInt64(d.General.Traffic.OverallBandwidthTrotteling)),
		TrafficPerHostBandwidth:        types.Int64Value(tools.StringToInt64(d.General.Traffic.PerHostTrotteling)),
		ParentProxyEnabled:             types.BoolValue(tools.StringToBool(d.General.Parentproxy.Enabled)),
		ParentProxyHost:                types.StringValue(d.General.Parentproxy.Host),
		ParentProxyAuthEnabled:         types.BoolValue(tools.StringToBool(d.General.Parentproxy.Enableauth)),
		ParentProxyUsername:            types.StringValue(d.General.Parentproxy.User),
		ParentProxyPassword:            types.StringValue(d.General.Parentproxy.Password),
		ParentProxyPort:                types.Int64Value(tools.StringToInt64(d.General.Parentproxy.Port)),
		ParentProxyLocalDomains:        tools.StringSliceToSet(d.General.Parentproxy.Localdomains),
		ParentProxyLocalIPs:            tools.StringSliceToSet(d.General.Parentproxy.Localips),
		ForwardInterfaces:              tools.StringSliceToSet(d.Forward.Interfaces),
		ForwardPort:                    types.Int64Value(tools.StringToInt64(d.Forward.Port)),
		ForwardSSLBumpPort:             types.Int64Value(tools.StringToInt64(d.Forward.Sslbumpport)),
		ForwardSSLInspection:           types.BoolValue(tools.StringToBool(d.Forward.Sslbump)),
		ForwardSSLSNIOnly:              types.BoolValue(tools.StringToBool(d.Forward.Sslurlonly)),
		ForwardSSLCA:                   types.StringValue(string(d.Forward.Sslcertificate)),
		ForwardSSLNoBumpSites:          tools.StringSliceToSet(d.Forward.Sslnobumpsites),
		ForwardWorkers:                 types.Int64Value(tools.StringToInt64(d.Forward.Workers)),
		ForwardSSLCacheSize:            types.Int64Value(tools.StringToInt64(d.Forward.SslCrtdStorageMaxSize)),
		ForwardSSLCertWorkers:          types.Int64Value(tools.StringToInt64(d.Forward.SslcrtdChildren)),
		SNMPEnabled:                    types.BoolValue(tools.StringToBool(d.Forward.SnmpEnable)),
		SNMPPort:                       types.Int64Value(tools.StringToInt64(d.Forward.SnmpPort)),
		SNMPPassword:                   types.StringValue(d.Forward.SnmpPassword),
		FTPInterfaces:                  tools.StringSliceToSet(d.Forward.FtpInterfaces),
		FTPPort:                        types.Int64Value(tools.StringToInt64(d.Forward.FtpPort)),
		FTPTransparentMode:             types.BoolValue(tools.StringToBool(d.Forward.FtpTransparentMode)),
		ForwardAllowInterfaceSubnets:   types.BoolValue(tools.StringToBool(d.Forward.AddACLforInterfaceSubnets)),
		ForwardTransparentMode:         types.BoolValue(tools.StringToBool(d.Forward.TransparentMode)),
		ACLAllowedSubnets:              tools.StringSliceToSet(d.Forward.ACL.AllowedSubnets),
		ACLUnrestricted:                tools.StringSliceToSet(d.Forward.ACL.Unrestricted),
		ACLBannedHosts:                 tools.StringSliceToSet(d.Forward.ACL.BannedHosts),
		ACLWhitelistBannedHosts:        types.BoolValue(tools.StringToBool(d.Forward.ACL.AllowWhitelistBannedHosts)),
		ACLWhitelist:                   tools.StringSliceToSet(d.Forward.ACL.WhiteList),
		ACLBlacklist:                   tools.StringSliceToSet(d.Forward.ACL.BlackList),
		ACLBlockedBrowsers:             tools.StringSliceToSet(d.Forward.ACL.Browser),
		ACLBlockedMimeTypes:            tools.StringSliceToSet(d.Forward.ACL.MimeType),
		ACLGoogleAppsDomain:            types.StringValue(d.Forward.ACL.Googleapps),
		ACLYoutubeFilter:               types.StringValue(string(d.Forward.ACL.Youtube)),
		ACLSafePorts:                   tools.StringSliceToSet(d.Forward.ACL.SafePorts),
		ACLSSLPorts:                    tools.StringSliceToSet(d.Forward.ACL.SslPorts),
		ICAPEnabled:                    types.BoolValue(tools.StringToBool(d.Forward.ICAP.Enable)),
		ICAPRequestURL:                 types.StringValue(d.Forward.ICAP.RequestURL),
		ICAPResponseURL:                types.StringValue(d.Forward.ICAP.ResponseURL),
		ICAPSendClientIP:               types.BoolValue(tools.StringToBool(d.Forward.ICAP.SendClientIP)),
		ICAPSendUsername:               types.BoolValue(tools.StringToBool(d.Forward.ICAP.SendUsername)),
		ICAPEncodeUsername:             types.BoolValue(tools.StringToBool(d.Forward.ICAP.EncodeUsername)),
		ICAPUsernameHeader:             types.StringValue(d.Forward.ICAP.UsernameHeader),
		ICAPPreviewEnabled:             types.BoolValue(tools.StringToBool(d.Forward.ICAP.EnablePreview)),
		ICAPPreviewSize:                types.Int64Value(tools.StringToInt64(d.Forward.ICAP.PreviewSize)),
		ICAPOptionsTTL:                 types.Int64Value(tools.StringToInt64(d.Forward.ICAP.OptionsTTL)),
		ICAPExclude:                    tools.StringSliceToSet(d.Forward.ICAP.Exclude),
		AuthMethods:                    tools.StringSliceToSet(d.Forward.Authentication.Method),
		AuthEnforceGroups:              tools.StringSliceToSet(d.Forward.Authentication.AuthEnforceGroup),
		AuthPrompt:                     types.StringValue(d.Forward.Authentication.Realm),
		AuthCredentialsTTL:             types.Int64Value(tools.StringToInt64(d.Forward.Authentication.Credentialsttl)),
		AuthProcesses:                  types.Int64Value(tools.StringToInt64(d.Forward.Authentication.Children)),
		Id:                             types.StringValue(settingsID),
	}, nil
}
