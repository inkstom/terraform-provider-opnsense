package dnscryptproxy

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/dnscryptproxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "dnscrypt_proxy_settings"

type settingsResourceModel struct {
	Enabled               types.Bool   `tfsdk:"enabled"`
	ListenAddresses       types.Set    `tfsdk:"listen_addresses"`
	AllowPrivilegedPorts  types.Bool   `tfsdk:"allow_privileged_ports"`
	MaxClients            types.Int64  `tfsdk:"max_clients"`
	IPv4Servers           types.Bool   `tfsdk:"ipv4_servers"`
	IPv6Servers           types.Bool   `tfsdk:"ipv6_servers"`
	DnscryptServers       types.Bool   `tfsdk:"dnscrypt_servers"`
	DohServers            types.Bool   `tfsdk:"doh_servers"`
	OdohServers           types.Bool   `tfsdk:"odoh_servers"`
	RequireDnssec         types.Bool   `tfsdk:"require_dnssec"`
	RequireNolog          types.Bool   `tfsdk:"require_nolog"`
	RequireNofilter       types.Bool   `tfsdk:"require_nofilter"`
	ForceTcp              types.Bool   `tfsdk:"force_tcp"`
	Proxy                 types.String `tfsdk:"proxy"`
	Timeout               types.Int64  `tfsdk:"timeout"`
	Keepalive             types.Int64  `tfsdk:"keepalive"`
	CertRefreshDelay      types.Int64  `tfsdk:"cert_refresh_delay"`
	DnscryptEphemeralKeys types.Bool   `tfsdk:"dnscrypt_ephemeral_keys"`
	TLSSessionTickets     types.Bool   `tfsdk:"tls_session_tickets"`
	FallbackResolver      types.String `tfsdk:"fallback_resolver"`
	BlockIPv6             types.Bool   `tfsdk:"block_ipv6"`
	Cache                 types.Bool   `tfsdk:"cache"`
	CacheSize             types.Int64  `tfsdk:"cache_size"`
	CacheMinTTL           types.Int64  `tfsdk:"cache_min_ttl"`
	CacheMaxTTL           types.Int64  `tfsdk:"cache_max_ttl"`
	CacheNegMinTTL        types.Int64  `tfsdk:"cache_neg_min_ttl"`
	CacheNegMaxTTL        types.Int64  `tfsdk:"cache_neg_max_ttl"`
	ServerList            types.Set    `tfsdk:"server_list"`
	QueryLogs             types.Bool   `tfsdk:"query_logs"`
	DisabledServerList    types.Set    `tfsdk:"disabled_server_list"`
	RelayList             types.Set    `tfsdk:"relay_list"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "DNSCrypt-Proxy general settings (Services > DNSCrypt-Proxy > Configuration > General). Requires the `os-dnscrypt-proxy` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"dnscrypt_proxy_settings\"`); destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":                 tools.KeepBool("This will activate DNSCrypt-Proxy service."),
			"listen_addresses":        tools.KeepSet("Set the IP address/port combinations this service should listen on."),
			"allow_privileged_ports":  tools.KeepBool("This will allow you to run the service on port 53."),
			"max_clients":             tools.KeepInt("Set the maximum number of simultaneous client connections to accept.", int64validator.Between(1, 10000)),
			"ipv4_servers":            tools.KeepBool("Let DNSCrypt-Proxy use IPv4 enabled servers."),
			"ipv6_servers":            tools.KeepBool("Let DNSCrypt-Proxy use IPv6 enabled servers."),
			"dnscrypt_servers":        tools.KeepBool("Let DNSCrypt-Proxy use servers with DNSCrypt protocol enabled."),
			"doh_servers":             tools.KeepBool("Let DNSCrypt-Proxy use servers with DNS-over-HTTPS protocol enabled."),
			"odoh_servers":            tools.KeepBool("Let DNSCrypt-Proxy use servers with Oblivious-DNS-over-HTTPS protocol enabled. Note: If checked you must provide ODoH target and relay servers manually!"),
			"require_dnssec":          tools.KeepBool("Only use DNS server with DNSSEC enabled."),
			"require_nolog":           tools.KeepBool("Only use DNS server without user request logging."),
			"require_nofilter":        tools.KeepBool("Only use DNS server without own blacklisting. There are many servers deleting ads or with parental control enabled."),
			"force_tcp":               tools.KeepBool("Always use TCP to connect to upstream servers. This can be can be useful if you need to route everything through Tor, otherwise keep it disabled."),
			"proxy":                   tools.KeepString("Use this to route all TCP connections to a local Tor node, format has to be like 127.0.0.1:9050."),
			"timeout":                 tools.KeepInt("How long a DNS query will wait for a response in milliseconds.", int64validator.Between(100, 10000)),
			"keepalive":               tools.KeepInt("Keepalive for HTTP (HTTPS, HTTP/2) queries in seconds.", int64validator.Between(1, 600)),
			"cert_refresh_delay":      tools.KeepInt("Delay in minutes after which certificates are reloaded.", int64validator.Between(1, 3600)),
			"dnscrypt_ephemeral_keys": tools.KeepBool("Create a new, unique key for every single DNS query. This may improve privacy but can also have a significant impact on CPU usage."),
			"tls_session_tickets":     tools.KeepBool("Use TLS session tickets. Disabling them increases privacy but also latency."),
			"fallback_resolver":       tools.KeepString("This is a normal, non-encrypted DNS resolver, that will be only used for one-shot queries when retrieving the initial resolvers list, and only if the system DNS configuration does not work. Format is e.g. 9.9.9.9:53."),
			"block_ipv6":              tools.KeepBool("Immediately respond to IPv6-related queries with an empty response. This makes things faster when there is no IPv6 connectivity."),
			"cache":                   tools.KeepBool("Enable a DNS cache to reduce latency and outgoing traffic."),
			"cache_size":              tools.KeepInt("Set the cache size.", int64validator.Between(1, 20480)),
			"cache_min_ttl":           tools.KeepInt("Minimum TTL for cached entries.", int64validator.Between(1, 3600)),
			"cache_max_ttl":           tools.KeepInt("Maximum TTL for cached entries.", int64validator.Between(1, 86400)),
			"cache_neg_min_ttl":       tools.KeepInt("Minimum TTL for negatively cached entries.", int64validator.Between(1, 3600)),
			"cache_neg_max_ttl":       tools.KeepInt("Maximum TTL for negatively cached entries.", int64validator.Between(1, 86400)),
			"server_list":             tools.KeepSet("Set a list of [known servers](https://dnscrypt.info/public-servers) e.g. if you want to stick with Cisco only. You can also put your manually added servers here. Please use on your own risk."),
			"query_logs":              tools.KeepBool("This will enable/disable local logs. This includes both [query_log] and [nx_log] as described in the DNSCrypt-Proxy documentation."),
			"disabled_server_list":    tools.KeepSet("Exclude servers from automatic selection. Add any specific server names here if you do not want to use them for any reason."),
			"relay_list":              tools.KeepSet("Set a list of [relays](https://github.com/DNSCrypt/dnscrypt-resolvers#list-of-dnscrypt-relays). Will be used for relaying to all configured servers."),
			"id":                      schema.StringAttribute{Computed: true, MarkdownDescription: "Always `dnscrypt_proxy_settings`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*dnscryptproxy.General, error) {
	return &dnscryptproxy.General{
		Enabled:                  tools.BoolToString(d.Enabled.ValueBool()),
		ListenAddresses:          api.SelectedMapList(tools.SetToStringSlice(d.ListenAddresses)),
		AllowPrivileged:          tools.BoolToString(d.AllowPrivilegedPorts.ValueBool()),
		MaxClients:               tools.Int64ToStringNegative(d.MaxClients.ValueInt64()),
		Ipv4Servers:              tools.BoolToString(d.IPv4Servers.ValueBool()),
		Ipv6Servers:              tools.BoolToString(d.IPv6Servers.ValueBool()),
		DnscryptServers:          tools.BoolToString(d.DnscryptServers.ValueBool()),
		DohServers:               tools.BoolToString(d.DohServers.ValueBool()),
		OdohServers:              tools.BoolToString(d.OdohServers.ValueBool()),
		RequireDnssec:            tools.BoolToString(d.RequireDnssec.ValueBool()),
		RequireNolog:             tools.BoolToString(d.RequireNolog.ValueBool()),
		RequireNofilter:          tools.BoolToString(d.RequireNofilter.ValueBool()),
		ForceTcp:                 tools.BoolToString(d.ForceTcp.ValueBool()),
		Proxy:                    d.Proxy.ValueString(),
		Timeout:                  tools.Int64ToStringNegative(d.Timeout.ValueInt64()),
		Keepalive:                tools.Int64ToStringNegative(d.Keepalive.ValueInt64()),
		CertRefreshDelay:         tools.Int64ToStringNegative(d.CertRefreshDelay.ValueInt64()),
		DnscryptEphemeralKeys:    tools.BoolToString(d.DnscryptEphemeralKeys.ValueBool()),
		TlsDisableSessionTickets: tools.BoolToString(!d.TLSSessionTickets.ValueBool()),
		FallbackResolver:         d.FallbackResolver.ValueString(),
		BlockIpv6:                tools.BoolToString(d.BlockIPv6.ValueBool()),
		Cache:                    tools.BoolToString(d.Cache.ValueBool()),
		CacheSize:                tools.Int64ToStringNegative(d.CacheSize.ValueInt64()),
		CacheMinTtl:              tools.Int64ToStringNegative(d.CacheMinTTL.ValueInt64()),
		CacheMaxTtl:              tools.Int64ToStringNegative(d.CacheMaxTTL.ValueInt64()),
		CacheNegMinTtl:           tools.Int64ToStringNegative(d.CacheNegMinTTL.ValueInt64()),
		CacheNegMaxTtl:           tools.Int64ToStringNegative(d.CacheNegMaxTTL.ValueInt64()),
		ServerList:               api.SelectedMapList(tools.SetToStringSlice(d.ServerList)),
		QueryLogs:                tools.BoolToString(d.QueryLogs.ValueBool()),
		DisabledServerList:       api.SelectedMapList(tools.SetToStringSlice(d.DisabledServerList)),
		RelayList:                api.SelectedMapList(tools.SetToStringSlice(d.RelayList)),
	}, nil
}

func convertSettingsStructToSchema(d *dnscryptproxy.General) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:               types.BoolValue(tools.StringToBool(d.Enabled)),
		ListenAddresses:       tools.StringSliceToSet(d.ListenAddresses),
		AllowPrivilegedPorts:  types.BoolValue(tools.StringToBool(d.AllowPrivileged)),
		MaxClients:            types.Int64Value(tools.StringToInt64(d.MaxClients)),
		IPv4Servers:           types.BoolValue(tools.StringToBool(d.Ipv4Servers)),
		IPv6Servers:           types.BoolValue(tools.StringToBool(d.Ipv6Servers)),
		DnscryptServers:       types.BoolValue(tools.StringToBool(d.DnscryptServers)),
		DohServers:            types.BoolValue(tools.StringToBool(d.DohServers)),
		OdohServers:           types.BoolValue(tools.StringToBool(d.OdohServers)),
		RequireDnssec:         types.BoolValue(tools.StringToBool(d.RequireDnssec)),
		RequireNolog:          types.BoolValue(tools.StringToBool(d.RequireNolog)),
		RequireNofilter:       types.BoolValue(tools.StringToBool(d.RequireNofilter)),
		ForceTcp:              types.BoolValue(tools.StringToBool(d.ForceTcp)),
		Proxy:                 types.StringValue(d.Proxy),
		Timeout:               types.Int64Value(tools.StringToInt64(d.Timeout)),
		Keepalive:             types.Int64Value(tools.StringToInt64(d.Keepalive)),
		CertRefreshDelay:      types.Int64Value(tools.StringToInt64(d.CertRefreshDelay)),
		DnscryptEphemeralKeys: types.BoolValue(tools.StringToBool(d.DnscryptEphemeralKeys)),
		TLSSessionTickets:     types.BoolValue(!tools.StringToBool(d.TlsDisableSessionTickets)),
		FallbackResolver:      types.StringValue(d.FallbackResolver),
		BlockIPv6:             types.BoolValue(tools.StringToBool(d.BlockIpv6)),
		Cache:                 types.BoolValue(tools.StringToBool(d.Cache)),
		CacheSize:             types.Int64Value(tools.StringToInt64(d.CacheSize)),
		CacheMinTTL:           types.Int64Value(tools.StringToInt64(d.CacheMinTtl)),
		CacheMaxTTL:           types.Int64Value(tools.StringToInt64(d.CacheMaxTtl)),
		CacheNegMinTTL:        types.Int64Value(tools.StringToInt64(d.CacheNegMinTtl)),
		CacheNegMaxTTL:        types.Int64Value(tools.StringToInt64(d.CacheNegMaxTtl)),
		ServerList:            tools.StringSliceToSet(d.ServerList),
		QueryLogs:             types.BoolValue(tools.StringToBool(d.QueryLogs)),
		DisabledServerList:    tools.StringSliceToSet(d.DisabledServerList),
		RelayList:             tools.StringSliceToSet(d.RelayList),
		Id:                    types.StringValue(settingsID),
	}, nil
}
