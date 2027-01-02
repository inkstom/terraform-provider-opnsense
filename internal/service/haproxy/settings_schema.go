package haproxy

import (
	"slices"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/haproxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "haproxy_settings"

type settingsResourceModel struct {
	Enabled                              types.Bool   `tfsdk:"enabled"`
	GracefulStop                         types.Bool   `tfsdk:"graceful_stop"`
	HardStopAfter                        types.String `tfsdk:"hard_stop_after"`
	CloseSpreadTime                      types.String `tfsdk:"close_spread_time"`
	SeamlessReload                       types.Bool   `tfsdk:"seamless_reload"`
	PeersEnabled                         types.Bool   `tfsdk:"peers_enabled"`
	PeersName1                           types.String `tfsdk:"peers_name1"`
	PeersListen1                         types.String `tfsdk:"peers_listen1"`
	PeersPort1                           types.Int64  `tfsdk:"peers_port1"`
	PeersName2                           types.String `tfsdk:"peers_name2"`
	PeersListen2                         types.String `tfsdk:"peers_listen2"`
	PeersPort2                           types.Int64  `tfsdk:"peers_port2"`
	TuningRunAsRoot                      types.Bool   `tfsdk:"tuning_run_as_root"`
	TuningMaxConnections                 types.Int64  `tfsdk:"tuning_max_connections"`
	TuningThreads                        types.Int64  `tfsdk:"tuning_threads"`
	TuningResolversPrefer                types.String `tfsdk:"tuning_resolvers_prefer"`
	TuningSSLServerVerify                types.String `tfsdk:"tuning_ssl_server_verify"`
	TuningMaxDHSize                      types.Int64  `tfsdk:"tuning_max_dh_size"`
	TuningBufferSize                     types.Int64  `tfsdk:"tuning_buffer_size"`
	TuningSpreadChecks                   types.Int64  `tfsdk:"tuning_spread_checks"`
	TuningBogusProxyEnabled              types.Bool   `tfsdk:"tuning_bogus_proxy_enabled"`
	TuningLuaMaxMem                      types.Int64  `tfsdk:"tuning_lua_max_mem"`
	TuningCustomOptions                  types.String `tfsdk:"tuning_custom_options"`
	TuningOCSPUpdateEnabled              types.Bool   `tfsdk:"tuning_ocsp_update_enabled"`
	TuningOCSPUpdateMinDelay             types.Int64  `tfsdk:"tuning_ocsp_update_min_delay"`
	TuningOCSPUpdateMaxDelay             types.Int64  `tfsdk:"tuning_ocsp_update_max_delay"`
	TuningSSLDefaultsEnabled             types.Bool   `tfsdk:"tuning_ssl_defaults_enabled"`
	TuningSSLBindOptions                 types.Set    `tfsdk:"tuning_ssl_bind_options"`
	TuningSSLMinVersion                  types.String `tfsdk:"tuning_ssl_min_version"`
	TuningSSLMaxVersion                  types.String `tfsdk:"tuning_ssl_max_version"`
	TuningSSLCipherList                  types.String `tfsdk:"tuning_ssl_cipher_list"`
	TuningSSLCipherSuites                types.String `tfsdk:"tuning_ssl_cipher_suites"`
	TuningH2InitialWindowSize            types.Int64  `tfsdk:"tuning_h2_initial_window_size"`
	TuningH2InitialWindowSizeOutgoing    types.Int64  `tfsdk:"tuning_h2_initial_window_size_outgoing"`
	TuningH2InitialWindowSizeIncoming    types.Int64  `tfsdk:"tuning_h2_initial_window_size_incoming"`
	TuningH2MaxConcurrentStreams         types.Int64  `tfsdk:"tuning_h2_max_concurrent_streams"`
	TuningH2MaxConcurrentStreamsOutgoing types.Int64  `tfsdk:"tuning_h2_max_concurrent_streams_outgoing"`
	TuningH2MaxConcurrentStreamsIncoming types.Int64  `tfsdk:"tuning_h2_max_concurrent_streams_incoming"`
	DefaultsMaxConnections               types.Int64  `tfsdk:"defaults_max_connections"`
	DefaultsMaxConnectionsServers        types.Int64  `tfsdk:"defaults_max_connections_servers"`
	DefaultsTimeoutClient                types.String `tfsdk:"defaults_timeout_client"`
	DefaultsTimeoutConnect               types.String `tfsdk:"defaults_timeout_connect"`
	DefaultsTimeoutCheck                 types.String `tfsdk:"defaults_timeout_check"`
	DefaultsTimeoutServer                types.String `tfsdk:"defaults_timeout_server"`
	DefaultsRetries                      types.Int64  `tfsdk:"defaults_retries"`
	DefaultsRedispatch                   types.String `tfsdk:"defaults_redispatch"`
	DefaultsInitAddr                     types.List   `tfsdk:"defaults_init_addr"`
	DefaultsCustomOptions                types.String `tfsdk:"defaults_custom_options"`
	LoggingHost                          types.String `tfsdk:"logging_host"`
	LoggingFacility                      types.String `tfsdk:"logging_facility"`
	LoggingLevel                         types.String `tfsdk:"logging_level"`
	LoggingLength                        types.Int64  `tfsdk:"logging_length"`
	StatsEnabled                         types.Bool   `tfsdk:"stats_enabled"`
	StatsPort                            types.Int64  `tfsdk:"stats_port"`
	StatsRemoteEnabled                   types.Bool   `tfsdk:"stats_remote_enabled"`
	StatsRemoteBind                      types.Set    `tfsdk:"stats_remote_bind"`
	StatsAuthEnabled                     types.Bool   `tfsdk:"stats_auth_enabled"`
	StatsUsers                           types.Set    `tfsdk:"stats_users"`
	StatsAllowedUserIDs                  types.Set    `tfsdk:"stats_allowed_user_ids"`
	StatsAllowedGroupIDs                 types.Set    `tfsdk:"stats_allowed_group_ids"`
	StatsCustomOptions                   types.String `tfsdk:"stats_custom_options"`
	StatsPrometheusEnabled               types.Bool   `tfsdk:"stats_prometheus_enabled"`
	StatsPrometheusBind                  types.Set    `tfsdk:"stats_prometheus_bind"`
	StatsPrometheusPath                  types.String `tfsdk:"stats_prometheus_path"`
	CacheEnabled                         types.Bool   `tfsdk:"cache_enabled"`
	CacheTotalMaxSize                    types.Int64  `tfsdk:"cache_total_max_size"`
	CacheMaxAge                          types.Int64  `tfsdk:"cache_max_age"`
	CacheMaxObjectSize                   types.Int64  `tfsdk:"cache_max_object_size"`
	CacheProcessVary                     types.Bool   `tfsdk:"cache_process_vary"`
	CacheMaxSecondaryEntries             types.Int64  `tfsdk:"cache_max_secondary_entries"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	const keep = " Unset keeps the current value."
	keepBool := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
	}
	keepInt := func(desc string) schema.Int64Attribute {
		return schema.Int64Attribute{MarkdownDescription: desc + " `-1` leaves it empty." + keep, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}}
	}
	keepString := func(desc string, v ...validator.String) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: desc + keep, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: v}
	}
	keepSet := func(desc string, v ...validator.Set) schema.SetAttribute {
		return schema.SetAttribute{MarkdownDescription: desc + keep, ElementType: types.StringType, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()}, Validators: v}
	}
	keepList := func(desc string, v ...validator.List) schema.ListAttribute {
		return schema.ListAttribute{MarkdownDescription: desc + keep, ElementType: types.StringType, Optional: true, Computed: true,
			PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()}, Validators: v}
	}
	statsUsers := keepSet("Users allowed to access the statistics page, as `username:password` pairs. OPNsense stores and returns the passwords in plain text.")
	statsUsers.Sensitive = true

	return schema.Schema{
		MarkdownDescription: "HAProxy general settings (Services > HAProxy > Settings): service, peers, tuning, defaults, logging, statistics and cache. " +
			"Requires the `os-haproxy` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + settingsID + "\"`); " +
			"destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":                                   keepBool("Enable or disable the HAProxy service."),
			"graceful_stop":                             keepBool("Enable HAProxy's graceful stop mode. In this mode HAProxy will continue to process existing connections until they close. Note that this may severely slow down HAProxy's shutdown, depending on the configured timeout values. If graceful stop mode is not enabled, HAProxy will use the hard stop mode where it immediately quits and all established connections are closed. Hard stop mode is recommended."),
			"hard_stop_after":                           keepString("Set the maximum time allowed to perform a clean graceful stop. HAProxy will terminate all open connections when the timeout is reached. This may be used to ensure that the instance will quit even if connections remain opened. Defaults to milliseconds. Optionally the unit may be specified as either \"d\", \"h\", \"m\", \"s\", \"ms\" or \"us\"."),
			"close_spread_time":                         keepString("Specifies a time window during which connection closing will be spread during a soft-stop operation. Idle connections will all be closed at once if this option is not set, which may cause reconnecting clients to rush against the process. For best results, it should set lower than the \"Graceful stop timout\" option. Defaults to milliseconds. Optionally the unit may be specified as either \"d\", \"h\", \"m\", \"s\", \"ms\" or \"us\"."),
			"seamless_reload":                           keepBool("HAProxy will handle service restarts in a way that no connections are dropped. This is the best restart mode, because it has no impact on user experience. That being said, there might be edge cases where seamless reloads lead to unexpected behaviour."),
			"peers_enabled":                             keepBool("Enable or disable HAProxy peers. This will propagate entries of any data-types in stick-tables between several HAProxy instances over TCP connections in a multi-master fashion."),
			"peers_name1":                               keepString("The name of the first peer. This is usually the fully qualified domain name. If the name matches the system hostname, then this peer is automatically configured as local peer."),
			"peers_listen1":                             keepString("The listen address of the first peer: the local peer's listen address or the remote peer's address."),
			"peers_port1":                               keepInt("The TCP port used for connections to the first peer. It must not be used by any other service."),
			"peers_name2":                               keepString("The name of the second peer. This is usually the fully qualified domain name. If the name matches the system hostname, then this peer is automatically configured as local peer."),
			"peers_listen2":                             keepString("The listen address of the second peer: the local peer's listen address or the remote peer's address."),
			"peers_port2":                               keepInt("The TCP port used for connections to the second peer. It must not be used by any other service."),
			"tuning_run_as_root":                        keepBool("Enable or disable HAProxy running as user root. Enabling this option is strongly discouraged. Note: Running as user root could be a security issue but it may be required by some features."),
			"tuning_max_connections":                    keepInt("Sets the maximum number of concurrent connections per HAProxy process. Note: Consider raising the settings for kern.maxfiles and kern.maxfilesperproc in System: Settings: Tunables, otherwise HAProxy will fail to open the specified number of connections."),
			"tuning_threads":                            keepInt("Number of threads to create for each HAProxy process."),
			"tuning_resolvers_prefer":                   keepString("This option allows to choose which IP family is preferred when resolving DNS names. This is useful when IPv6 or IPv4 is not available. It solves a common issue with OCSP updates. One of `\"\"`, `ipv4`, `ipv6`.", stringvalidator.OneOf("", "ipv4", "ipv6")),
			"tuning_ssl_server_verify":                  keepString("This enforces a certain behavior for SSL verify on servers, ignoring per-server settings. If set to 'enforce verify', server certificates are verified. If set to 'disable verify', server certificates are not verified. The default is 'no preference' to only use per-server configurations and not enforce a global default for all servers. One of `ignore`, `required`, `none`.", stringvalidator.OneOf("ignore", "required", "none")),
			"tuning_max_dh_size":                        keepInt("Sets the maximum size of the Diffie-Hellman parameters used for generating the ephemeral/temporary Diffie-Hellman key in case of DHE key exchange. Higher values will increase the CPU load."),
			"tuning_buffer_size":                        keepInt("Change the buffer size (in bytes). Lower values allow more sessions to coexist in the same amount of RAM, and higher values allow some applications with very large cookies to work. The default value is 16384. Note: It is strongly recommended not to change this from the default value, as very low values will break some services such as statistics, and values larger than default size will increase memory usage, possibly causing the system to run out of memory."),
			"tuning_spread_checks":                      keepInt("Add some randomness in the check interval between 0 and +/- 50%. A value between 2 and 5 seems to show good results. `0` disables it."),
			"tuning_bogus_proxy_enabled":                keepBool("A bug in the PROXY protocol v2 implementation was present in HAProxy up to version 2.1. Enabling this option reverts this old buggy behaviour."),
			"tuning_lua_max_mem":                        keepInt("Sets the maximum amount of RAM in megabytes per process usable by Lua. By default it is zero which means unlimited. It is important to set a limit to ensure that a bug in a script will not result in the system running out of memory."),
			"tuning_custom_options":                     keepString("These lines will be added to the global settings of to the HAProxy configuration file. Note: The syntax will not be checked, use at your own risk!"),
			"tuning_ocsp_update_enabled":                keepBool("Enable automatic OCSP response updates. Each OCSP response will be updated at least once an hour, and even more frequently if a given OCSP response has an expire date earlier than this one hour limit."),
			"tuning_ocsp_update_min_delay":              keepInt("Sets the minimum interval (in seconds) between two automatic updates of the same OCSP response."),
			"tuning_ocsp_update_max_delay":              keepInt("Sets the maximum interval (in seconds) between two automatic updates of the same OCSP response."),
			"tuning_ssl_defaults_enabled":               keepBool("Enable global SSL default values (the `tuning_ssl_*` attributes)."),
			"tuning_ssl_bind_options":                   keepSet("Used to enforce or disable certain SSL options. Each one of `no-sslv3`, `no-tlsv10`, `no-tlsv11`, `no-tlsv12`, `no-tlsv13`, `no-tls-tickets`, `force-sslv3`, `force-tlsv10`, `force-tlsv11`, `force-tlsv12`, `force-tlsv13`, `prefer-client-ciphers`, `strict-sni`.", setvalidator.ValueStringsAre(stringvalidator.OneOf("no-sslv3", "no-tlsv10", "no-tlsv11", "no-tlsv12", "no-tlsv13", "no-tls-tickets", "force-sslv3", "force-tlsv10", "force-tlsv11", "force-tlsv12", "force-tlsv13", "prefer-client-ciphers", "strict-sni"))),
			"tuning_ssl_min_version":                    keepString("This option enforces use of the specified version (or higher) on SSL connections. One of `\"\"`, `SSLv3`, `TLSv1.0`, `TLSv1.1`, `TLSv1.2`, `TLSv1.3`.", stringvalidator.OneOf("", "SSLv3", "TLSv1.0", "TLSv1.1", "TLSv1.2", "TLSv1.3")),
			"tuning_ssl_max_version":                    keepString("This option enforces use of the specified version (or lower) on SSL connections. One of `\"\"`, `SSLv3`, `TLSv1.0`, `TLSv1.1`, `TLSv1.2`, `TLSv1.3`.", stringvalidator.OneOf("", "SSLv3", "TLSv1.0", "TLSv1.1", "TLSv1.2", "TLSv1.3")),
			"tuning_ssl_cipher_list":                    keepString("It sets the default string describing the list of cipher algorithms (\"cipher suite\") that are negotiated during the SSL/TLS handshake up to TLSv1.2."),
			"tuning_ssl_cipher_suites":                  keepString("It sets the default string describing the list of cipher algorithms (\"cipher suite\") that are negotiated during the SSL/TLS handshake for TLSv1.3."),
			"tuning_h2_initial_window_size":             keepInt("Sets the default value for the HTTP/2 initial window size, on both incoming and outgoing connections. The default value is 65536."),
			"tuning_h2_initial_window_size_outgoing":    keepInt("Sets the HTTP/2 initial window size for outgoing connections, which is the number of bytes the server can respond to before waiting for an acknowledgment from HAProxy."),
			"tuning_h2_initial_window_size_incoming":    keepInt("Sets the HTTP/2 initial window size for incoming connections, which is the number of bytes the client can upload before waiting for an acknowledgment from HAProxy."),
			"tuning_h2_max_concurrent_streams":          keepInt("Sets the default HTTP/2 maximum number of concurrent streams per connection (i.e. the number of outstanding requests on a single connection). The default value is 100."),
			"tuning_h2_max_concurrent_streams_outgoing": keepInt("Sets the HTTP/2 maximum number of concurrent streams per outgoing connection (i.e. the number of outstanding requests on a single connection to a server)."),
			"tuning_h2_max_concurrent_streams_incoming": keepInt("Sets the HTTP/2 maximum number of concurrent streams per incoming connection (i.e. the number of outstanding requests on a single connection from a client)."),
			"defaults_max_connections":                  keepInt("Set the maximum number of concurrent connections for public services."),
			"defaults_max_connections_servers":          keepInt("Set the maximum number of concurrent connections for servers."),
			"defaults_timeout_client":                   keepString("Set the maximum inactivity time on the client side. Defaults to milliseconds. Optionally the unit may be specified as either \"d\", \"h\", \"m\", \"s\", \"ms\" or \"us\"."),
			"defaults_timeout_connect":                  keepString("Set the maximum time to wait for a connection attempt to a server to succeed. Defaults to milliseconds. Optionally the unit may be specified as either \"d\", \"h\", \"m\", \"s\", \"ms\" or \"us\"."),
			"defaults_timeout_check":                    keepString("Sets an additional read timeout for running health checks on a server. Defaults to milliseconds. Optionally the unit may be specified as either \"d\", \"h\", \"m\", \"s\", \"ms\" or \"us\"."),
			"defaults_timeout_server":                   keepString("Set the maximum inactivity time on the server side. Defaults to milliseconds. Optionally the unit may be specified as either \"d\", \"h\", \"m\", \"s\", \"ms\" or \"us\"."),
			"defaults_retries":                          keepInt("Set the number of retries to perform on a server after a connection failure (default is 3)."),
			"defaults_redispatch":                       keepString("Enable or disable session redistribution in case of connection failure. One of `\"\"`, `3`, `2`, `1`, `0`, `-1`, `-2`, `-3`.", stringvalidator.OneOf("", "3", "2", "1", "0", "-1", "-2", "-3")),
			"defaults_init_addr":                        keepList("Indicates in which order server addresses should be resolved upon startup. Method \"last\" suggests to pick the address which appears in the state file. Method \"libc\" uses the libc's internal resolver. Method \"none\" specifically indicates that the server should start without any valid IP address in a down state. It can be useful to ignore some DNS issues upon startup, waiting for the situation to get fixed later. Defaults to `[\"last\", \"libc\"]`. Each one of `last`, `libc`, `none`, tried in the order given. OPNsense reads the methods back in that fixed order, so the provider keeps your order while the same methods are set; a reorder made in the GUI is not detected.", listvalidator.UniqueValues(), listvalidator.ValueStringsAre(stringvalidator.OneOf("last", "libc", "none"))),
			"defaults_custom_options":                   keepString("These lines will be added to the defaults settings of to the HAProxy configuration file. Note: The syntax will not be checked, use at your own risk!"),
			"logging_host":                              keepString("Indicates where to send the logs. Takes an IPv4 or IPv6 address optionally followed by a colon (':') and a UDP port, i.e. 127.0.0.1 or 10.0.0.1:514."),
			"logging_facility":                          keepString("Choose one of the 24 standard syslog facilities. The default value is local0. One of `alert`, `audit`, `auth2`, `auth`, `cron2`, `cron`, `daemon`, `ftp`, `kern`, `local0`, `local1`, `local2`, `local3`, `local4`, `local5`, `local6`, `local7`, `lpr`, `mail`, `news`, `ntp`, `syslog`, `user`, `uucp`.", stringvalidator.OneOf("alert", "audit", "auth2", "auth", "cron2", "cron", "daemon", "ftp", "kern", "local0", "local1", "local2", "local3", "local4", "local5", "local6", "local7", "lpr", "mail", "news", "ntp", "syslog", "user", "uucp")),
			"logging_level":                             keepString("Can be specified to filter outgoing messages. By default, all messages are sent. If a level is specified, only messages with a severity at least as important as this level will be sent. One of `\"\"`, `alert`, `crit`, `debug`, `emerg`, `err`, `info`, `notice`, `warning`.", stringvalidator.OneOf("", "alert", "crit", "debug", "emerg", "err", "info", "notice", "warning")),
			"logging_length":                            keepInt("Specify an optional maximum line length in characters. Log lines larger than this value will be truncated before being sent. The reason is that syslog servers act differently on log line length. All servers support the default value of 1024 characters, but some servers simply drop larger lines while others do log them."),
			"stats_enabled":                             keepBool("Enable HAProxy's statistics page."),
			"stats_port":                                keepInt("Choose a TCP port to be used for the local statistics page. The default value is 8822."),
			"stats_remote_enabled":                      keepBool("Enable remote access to HAProxy's statistics page. This may be a security risk if you do not enable authentication! Note that you need to add appropiate firewall rules for this to work."),
			"stats_remote_bind":                         keepSet("Configure listen addresses for the statistics page to enable remote access, i.e. 10.0.0.1:8080 or haproxy.example.com:8999."),
			"stats_auth_enabled":                        keepBool("Enable authentication for the statistics page."),
			"stats_users":                               statsUsers,
			"stats_allowed_user_ids":                    keepSet("UUIDs of the HAProxy users (`opnsense_haproxy_user`) allowed to access the statistics page."),
			"stats_allowed_group_ids":                   keepSet("UUIDs of the HAProxy groups (`opnsense_haproxy_group`) allowed to access the statistics page."),
			"stats_custom_options":                      keepString("These lines will be added to the statistics settings of to the HAProxy configuration file. Note: The syntax will not be checked, use at your own risk!"),
			"stats_prometheus_enabled":                  keepBool("Enable HAProxy's Prometheus exporter."),
			"stats_prometheus_bind":                     keepSet("Configure listen addresses for the prometheus exporter, i.e. 10.0.0.1:8404 or haproxy.example.com:8404."),
			"stats_prometheus_path":                     keepString("The path where the Prometheus exporter can be accessed."),
			"cache_enabled":                             keepBool("Enable HAProxy's cache which was designed to perform cache on small objects (favicon, css...). This is a minimalist low-maintenance cache which runs in RAM."),
			"cache_total_max_size":                      keepInt("Define the size in RAM of the cache in megabytes. This size is split in blocks of 1kB which are used by the cache entries. Its maximum value is 4095."),
			"cache_max_age":                             keepInt("Define the maximum expiration duration. Cache-Control response headers will be respected if they are less than this value. The default value is 60 seconds."),
			"cache_max_object_size":                     keepInt("Define the maximum size of the objects to be cached. Must not be greater than an half of the maximum size of the cache. If not set, it equals to a 256th of the cache size. All objects with sizes larger than this value will not be cached."),
			"cache_process_vary":                        keepBool("Enable or disable the processing of the Vary header. When disabled, a response containing such a header will never be cached."),
			"cache_max_secondary_entries":               keepInt("To add this cache parameter Vary support needs to be enabled. Define the maximum number of simultaneous secondary entries with the same primary key in the cache. Its default value is 10 and should be passed a strictly positive integer."),
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `" + settingsID + "`.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*haproxy.SettingsGeneral, error) {
	return &haproxy.SettingsGeneral{
		Enabled:         tools.BoolToString(d.Enabled.ValueBool()),
		GracefulStop:    tools.BoolToString(d.GracefulStop.ValueBool()),
		HardStopAfter:   d.HardStopAfter.ValueString(),
		CloseSpreadTime: d.CloseSpreadTime.ValueString(),
		SeamlessReload:  tools.BoolToString(d.SeamlessReload.ValueBool()),
		Peers: haproxy.SettingsPeers{
			Enabled: tools.BoolToString(d.PeersEnabled.ValueBool()),
			Name1:   d.PeersName1.ValueString(),
			Listen1: d.PeersListen1.ValueString(),
			Port1:   tools.Int64ToStringNegative(d.PeersPort1.ValueInt64()),
			Name2:   d.PeersName2.ValueString(),
			Listen2: d.PeersListen2.ValueString(),
			Port2:   tools.Int64ToStringNegative(d.PeersPort2.ValueInt64()),
		},
		Tuning: haproxy.SettingsTuning{
			Root:                           tools.BoolToString(d.TuningRunAsRoot.ValueBool()),
			MaxConnections:                 tools.Int64ToStringNegative(d.TuningMaxConnections.ValueInt64()),
			Nbthread:                       tools.Int64ToStringNegative(d.TuningThreads.ValueInt64()),
			ResolversPrefer:                api.SelectedMap(d.TuningResolversPrefer.ValueString()),
			SSLServerVerify:                api.SelectedMap(d.TuningSSLServerVerify.ValueString()),
			MaxDHSize:                      tools.Int64ToStringNegative(d.TuningMaxDHSize.ValueInt64()),
			BufferSize:                     tools.Int64ToStringNegative(d.TuningBufferSize.ValueInt64()),
			SpreadChecks:                   tools.Int64ToStringNegative(d.TuningSpreadChecks.ValueInt64()),
			BogusProxyEnabled:              tools.BoolToString(d.TuningBogusProxyEnabled.ValueBool()),
			LuaMaxMem:                      tools.Int64ToStringNegative(d.TuningLuaMaxMem.ValueInt64()),
			CustomOptions:                  d.TuningCustomOptions.ValueString(),
			OCSPUpdateEnabled:              tools.BoolToString(d.TuningOCSPUpdateEnabled.ValueBool()),
			OCSPUpdateMinDelay:             tools.Int64ToStringNegative(d.TuningOCSPUpdateMinDelay.ValueInt64()),
			OCSPUpdateMaxDelay:             tools.Int64ToStringNegative(d.TuningOCSPUpdateMaxDelay.ValueInt64()),
			SSLDefaultsEnabled:             tools.BoolToString(d.TuningSSLDefaultsEnabled.ValueBool()),
			SSLBindOptions:                 api.SelectedMapList(tools.SetToStringSlice(d.TuningSSLBindOptions)),
			SSLMinVersion:                  api.SelectedMap(d.TuningSSLMinVersion.ValueString()),
			SSLMaxVersion:                  api.SelectedMap(d.TuningSSLMaxVersion.ValueString()),
			SSLCipherList:                  d.TuningSSLCipherList.ValueString(),
			SSLCipherSuites:                d.TuningSSLCipherSuites.ValueString(),
			H2InitialWindowSize:            tools.Int64ToStringNegative(d.TuningH2InitialWindowSize.ValueInt64()),
			H2InitialWindowSizeOutgoing:    tools.Int64ToStringNegative(d.TuningH2InitialWindowSizeOutgoing.ValueInt64()),
			H2InitialWindowSizeIncoming:    tools.Int64ToStringNegative(d.TuningH2InitialWindowSizeIncoming.ValueInt64()),
			H2MaxConcurrentStreams:         tools.Int64ToStringNegative(d.TuningH2MaxConcurrentStreams.ValueInt64()),
			H2MaxConcurrentStreamsOutgoing: tools.Int64ToStringNegative(d.TuningH2MaxConcurrentStreamsOutgoing.ValueInt64()),
			H2MaxConcurrentStreamsIncoming: tools.Int64ToStringNegative(d.TuningH2MaxConcurrentStreamsIncoming.ValueInt64()),
		},
		Defaults: haproxy.SettingsDefaults{
			MaxConnections:        tools.Int64ToStringNegative(d.DefaultsMaxConnections.ValueInt64()),
			MaxConnectionsServers: tools.Int64ToStringNegative(d.DefaultsMaxConnectionsServers.ValueInt64()),
			TimeoutClient:         d.DefaultsTimeoutClient.ValueString(),
			TimeoutConnect:        d.DefaultsTimeoutConnect.ValueString(),
			TimeoutCheck:          d.DefaultsTimeoutCheck.ValueString(),
			TimeoutServer:         d.DefaultsTimeoutServer.ValueString(),
			Retries:               tools.Int64ToStringNegative(d.DefaultsRetries.ValueInt64()),
			Redispatch:            api.SelectedMap(toXKey(d.DefaultsRedispatch.ValueString())),
			InitAddr:              api.SelectedMapListOrdered(tools.ListToStringSlice(d.DefaultsInitAddr)),
			CustomOptions:         d.DefaultsCustomOptions.ValueString(),
		},
		Logging: haproxy.SettingsLogging{
			Host:     d.LoggingHost.ValueString(),
			Facility: api.SelectedMap(d.LoggingFacility.ValueString()),
			Level:    api.SelectedMap(d.LoggingLevel.ValueString()),
			Length:   tools.Int64ToStringNegative(d.LoggingLength.ValueInt64()),
		},
		Stats: haproxy.SettingsStats{
			Enabled:           tools.BoolToString(d.StatsEnabled.ValueBool()),
			Port:              tools.Int64ToStringNegative(d.StatsPort.ValueInt64()),
			RemoteEnabled:     tools.BoolToString(d.StatsRemoteEnabled.ValueBool()),
			RemoteBind:        api.SelectedMapList(tools.SetToStringSlice(d.StatsRemoteBind)),
			AuthEnabled:       tools.BoolToString(d.StatsAuthEnabled.ValueBool()),
			Users:             api.SelectedMapList(tools.SetToStringSlice(d.StatsUsers)),
			AllowedUsers:      api.SelectedMapList(tools.SetToStringSlice(d.StatsAllowedUserIDs)),
			AllowedGroups:     api.SelectedMapList(tools.SetToStringSlice(d.StatsAllowedGroupIDs)),
			CustomOptions:     d.StatsCustomOptions.ValueString(),
			PrometheusEnabled: tools.BoolToString(d.StatsPrometheusEnabled.ValueBool()),
			PrometheusBind:    api.SelectedMapList(tools.SetToStringSlice(d.StatsPrometheusBind)),
			PrometheusPath:    d.StatsPrometheusPath.ValueString(),
		},
		Cache: haproxy.SettingsCache{
			Enabled:             tools.BoolToString(d.CacheEnabled.ValueBool()),
			TotalMaxSize:        tools.Int64ToStringNegative(d.CacheTotalMaxSize.ValueInt64()),
			MaxAge:              tools.Int64ToStringNegative(d.CacheMaxAge.ValueInt64()),
			MaxObjectSize:       tools.Int64ToStringNegative(d.CacheMaxObjectSize.ValueInt64()),
			ProcessVary:         tools.BoolToString(d.CacheProcessVary.ValueBool()),
			MaxSecondaryEntries: tools.Int64ToStringNegative(d.CacheMaxSecondaryEntries.ValueInt64()),
		},
	}, nil
}

func convertSettingsStructToSchema(d *haproxy.SettingsGeneral) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:                              types.BoolValue(tools.StringToBool(d.Enabled)),
		GracefulStop:                         types.BoolValue(tools.StringToBool(d.GracefulStop)),
		HardStopAfter:                        types.StringValue(d.HardStopAfter),
		CloseSpreadTime:                      types.StringValue(d.CloseSpreadTime),
		SeamlessReload:                       types.BoolValue(tools.StringToBool(d.SeamlessReload)),
		PeersEnabled:                         types.BoolValue(tools.StringToBool(d.Peers.Enabled)),
		PeersName1:                           types.StringValue(d.Peers.Name1),
		PeersListen1:                         types.StringValue(d.Peers.Listen1),
		PeersPort1:                           types.Int64Value(tools.StringToInt64(d.Peers.Port1)),
		PeersName2:                           types.StringValue(d.Peers.Name2),
		PeersListen2:                         types.StringValue(d.Peers.Listen2),
		PeersPort2:                           types.Int64Value(tools.StringToInt64(d.Peers.Port2)),
		TuningRunAsRoot:                      types.BoolValue(tools.StringToBool(d.Tuning.Root)),
		TuningMaxConnections:                 types.Int64Value(tools.StringToInt64(d.Tuning.MaxConnections)),
		TuningThreads:                        types.Int64Value(tools.StringToInt64(d.Tuning.Nbthread)),
		TuningResolversPrefer:                types.StringValue(d.Tuning.ResolversPrefer.String()),
		TuningSSLServerVerify:                types.StringValue(d.Tuning.SSLServerVerify.String()),
		TuningMaxDHSize:                      types.Int64Value(tools.StringToInt64(d.Tuning.MaxDHSize)),
		TuningBufferSize:                     types.Int64Value(tools.StringToInt64(d.Tuning.BufferSize)),
		TuningSpreadChecks:                   types.Int64Value(tools.StringToInt64(d.Tuning.SpreadChecks)),
		TuningBogusProxyEnabled:              types.BoolValue(tools.StringToBool(d.Tuning.BogusProxyEnabled)),
		TuningLuaMaxMem:                      types.Int64Value(tools.StringToInt64(d.Tuning.LuaMaxMem)),
		TuningCustomOptions:                  types.StringValue(d.Tuning.CustomOptions),
		TuningOCSPUpdateEnabled:              types.BoolValue(tools.StringToBool(d.Tuning.OCSPUpdateEnabled)),
		TuningOCSPUpdateMinDelay:             types.Int64Value(tools.StringToInt64(d.Tuning.OCSPUpdateMinDelay)),
		TuningOCSPUpdateMaxDelay:             types.Int64Value(tools.StringToInt64(d.Tuning.OCSPUpdateMaxDelay)),
		TuningSSLDefaultsEnabled:             types.BoolValue(tools.StringToBool(d.Tuning.SSLDefaultsEnabled)),
		TuningSSLBindOptions:                 tools.StringSliceToSet(d.Tuning.SSLBindOptions),
		TuningSSLMinVersion:                  types.StringValue(d.Tuning.SSLMinVersion.String()),
		TuningSSLMaxVersion:                  types.StringValue(d.Tuning.SSLMaxVersion.String()),
		TuningSSLCipherList:                  types.StringValue(d.Tuning.SSLCipherList),
		TuningSSLCipherSuites:                types.StringValue(d.Tuning.SSLCipherSuites),
		TuningH2InitialWindowSize:            types.Int64Value(tools.StringToInt64(d.Tuning.H2InitialWindowSize)),
		TuningH2InitialWindowSizeOutgoing:    types.Int64Value(tools.StringToInt64(d.Tuning.H2InitialWindowSizeOutgoing)),
		TuningH2InitialWindowSizeIncoming:    types.Int64Value(tools.StringToInt64(d.Tuning.H2InitialWindowSizeIncoming)),
		TuningH2MaxConcurrentStreams:         types.Int64Value(tools.StringToInt64(d.Tuning.H2MaxConcurrentStreams)),
		TuningH2MaxConcurrentStreamsOutgoing: types.Int64Value(tools.StringToInt64(d.Tuning.H2MaxConcurrentStreamsOutgoing)),
		TuningH2MaxConcurrentStreamsIncoming: types.Int64Value(tools.StringToInt64(d.Tuning.H2MaxConcurrentStreamsIncoming)),
		DefaultsMaxConnections:               types.Int64Value(tools.StringToInt64(d.Defaults.MaxConnections)),
		DefaultsMaxConnectionsServers:        types.Int64Value(tools.StringToInt64(d.Defaults.MaxConnectionsServers)),
		DefaultsTimeoutClient:                types.StringValue(d.Defaults.TimeoutClient),
		DefaultsTimeoutConnect:               types.StringValue(d.Defaults.TimeoutConnect),
		DefaultsTimeoutCheck:                 types.StringValue(d.Defaults.TimeoutCheck),
		DefaultsTimeoutServer:                types.StringValue(d.Defaults.TimeoutServer),
		DefaultsRetries:                      types.Int64Value(tools.StringToInt64(d.Defaults.Retries)),
		DefaultsRedispatch:                   types.StringValue(fromXKey(d.Defaults.Redispatch.String())),
		DefaultsInitAddr:                     tools.StringSliceToList(d.Defaults.InitAddr),
		DefaultsCustomOptions:                types.StringValue(d.Defaults.CustomOptions),
		LoggingHost:                          types.StringValue(d.Logging.Host),
		LoggingFacility:                      types.StringValue(d.Logging.Facility.String()),
		LoggingLevel:                         types.StringValue(d.Logging.Level.String()),
		LoggingLength:                        types.Int64Value(tools.StringToInt64(d.Logging.Length)),
		StatsEnabled:                         types.BoolValue(tools.StringToBool(d.Stats.Enabled)),
		StatsPort:                            types.Int64Value(tools.StringToInt64(d.Stats.Port)),
		StatsRemoteEnabled:                   types.BoolValue(tools.StringToBool(d.Stats.RemoteEnabled)),
		StatsRemoteBind:                      tools.StringSliceToSet(d.Stats.RemoteBind),
		StatsAuthEnabled:                     types.BoolValue(tools.StringToBool(d.Stats.AuthEnabled)),
		StatsUsers:                           tools.StringSliceToSet(d.Stats.Users),
		StatsAllowedUserIDs:                  tools.StringSliceToSet(d.Stats.AllowedUsers),
		StatsAllowedGroupIDs:                 tools.StringSliceToSet(d.Stats.AllowedGroups),
		StatsCustomOptions:                   types.StringValue(d.Stats.CustomOptions),
		StatsPrometheusEnabled:               types.BoolValue(tools.StringToBool(d.Stats.PrometheusEnabled)),
		StatsPrometheusBind:                  tools.StringSliceToSet(d.Stats.PrometheusBind),
		StatsPrometheusPath:                  types.StringValue(d.Stats.PrometheusPath),
		CacheEnabled:                         types.BoolValue(tools.StringToBool(d.Cache.Enabled)),
		CacheTotalMaxSize:                    types.Int64Value(tools.StringToInt64(d.Cache.TotalMaxSize)),
		CacheMaxAge:                          types.Int64Value(tools.StringToInt64(d.Cache.MaxAge)),
		CacheMaxObjectSize:                   types.Int64Value(tools.StringToInt64(d.Cache.MaxObjectSize)),
		CacheProcessVary:                     types.BoolValue(tools.StringToBool(d.Cache.ProcessVary)),
		CacheMaxSecondaryEntries:             types.Int64Value(tools.StringToInt64(d.Cache.MaxSecondaryEntries)),
		Id:                                   types.StringValue(settingsID),
	}, nil
}

// keepInitAddrOrder keeps the configured init_addr order: OPNsense stores and
// renders the order sent, but reads the methods back in option order.
func keepInitAddrOrder(prior, read *settingsResourceModel) {
	if prior == nil || prior.DefaultsInitAddr.IsNull() || prior.DefaultsInitAddr.IsUnknown() {
		return
	}
	p := tools.ListToStringSlice(prior.DefaultsInitAddr)
	r := tools.ListToStringSlice(read.DefaultsInitAddr)
	slices.Sort(r)
	if slices.Equal(slices.Sorted(slices.Values(p)), r) {
		read.DefaultsInitAddr = prior.DefaultsInitAddr
	}
}
