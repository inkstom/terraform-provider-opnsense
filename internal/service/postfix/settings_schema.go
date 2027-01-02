package postfix

import (
	"strings"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/postfix"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsID = "postfix_settings"

type settingsResourceModel struct {
	Enabled                      types.Bool   `tfsdk:"enabled"`
	Hostname                     types.String `tfsdk:"hostname"`
	Domain                       types.String `tfsdk:"domain"`
	Origin                       types.String `tfsdk:"origin"`
	ListenAddresses              types.Set    `tfsdk:"listen_addresses"`
	ListenPort                   types.Int64  `tfsdk:"listen_port"`
	IpVersion                    types.String `tfsdk:"ip_version"`
	BindAddress                  types.String `tfsdk:"bind_address"`
	BindAddress6                 types.String `tfsdk:"bind_address6"`
	TrustedNetworks              types.Set    `tfsdk:"trusted_networks"`
	Banner                       types.String `tfsdk:"banner"`
	MessageSizeLimit             types.Int64  `tfsdk:"message_size_limit"`
	MasqueradeDomains            types.Set    `tfsdk:"masquerade_domains"`
	TLSServerCompatibility       types.String `tfsdk:"tls_server_compatibility"`
	TLSClientCompatibility       types.String `tfsdk:"tls_client_compatibility"`
	TLSWrapperMode               types.Bool   `tfsdk:"tls_wrapper_mode"`
	Certificate                  types.String `tfsdk:"certificate"`
	Ca                           types.String `tfsdk:"ca"`
	SmtpClientSecurity           types.String `tfsdk:"smtp_client_security"`
	SmartHost                    types.String `tfsdk:"smart_host"`
	SmtpAuthEnabled              types.Bool   `tfsdk:"smtp_auth_enabled"`
	SmtpAuthUsername             types.String `tfsdk:"smtp_auth_username"`
	SmtpAuthPassword             types.String `tfsdk:"smtp_auth_password"`
	EnforceRecipientCheck        types.Bool   `tfsdk:"enforce_recipient_check"`
	AdvancedHeloRestrictions     types.Bool   `tfsdk:"advanced_helo_restrictions"`
	AdvancedSenderRestrictions   types.Bool   `tfsdk:"advanced_sender_restrictions"`
	RejectUnknownClientHostname  types.Bool   `tfsdk:"reject_unknown_client_hostname"`
	RejectNonFqdnHeloHostname    types.Bool   `tfsdk:"reject_non_fqdn_helo_hostname"`
	RejectInvalidHeloHostname    types.Bool   `tfsdk:"reject_invalid_helo_hostname"`
	RejectUnknownHeloHostname    types.Bool   `tfsdk:"reject_unknown_helo_hostname"`
	RejectUnauthPipelining       types.Bool   `tfsdk:"reject_unauth_pipelining"`
	RejectUnknownSenderDomain    types.Bool   `tfsdk:"reject_unknown_sender_domain"`
	RejectUnknownRecipientDomain types.Bool   `tfsdk:"reject_unknown_recipient_domain"`
	RejectNonFqdnSender          types.Bool   `tfsdk:"reject_non_fqdn_sender"`
	RejectNonFqdnRecipient       types.Bool   `tfsdk:"reject_non_fqdn_recipient"`
	PermitSaslAuthenticated      types.Bool   `tfsdk:"permit_sasl_authenticated"`
	PermitTLSClientCerts         types.Bool   `tfsdk:"permit_tls_client_certs"`
	PermitTrustedNetworks        types.Bool   `tfsdk:"permit_trusted_networks"`
	RejectUnauthDestination      types.Bool   `tfsdk:"reject_unauth_destination"`
	RejectUnverifiedRecipient    types.Bool   `tfsdk:"reject_unverified_recipient"`
	DelayWarningTime             types.Int64  `tfsdk:"delay_warning_time"`

	Id types.String `tfsdk:"id"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Postfix general settings (Services > Postfix > General). OPNsense stores the SMTP authentication password in plain text and returns it from the API. Requires the `os-postfix` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"postfix_settings\"`); destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled":                         tools.KeepBool("This will activate the Postfix daemon."),
			"hostname":                        tools.KeepString("The 'System Hostname' parameter specifies the internet hostname of this mail system. The default is to use the fully-qualified domain name from gethostname(). It is used as a default value for many other configuration parameters."),
			"domain":                          tools.KeepString("The 'System Domain' parameter specifies the local internet domain name. The default is to use 'System Hostname' minus the first component. It is used as a default value for many other configuration parameters."),
			"origin":                          tools.KeepString("The 'System Origin' parameter specifies the domain that locally-posted mail appears to come from. The default is to append 'System Hostname', which is fine for small sites."),
			"listen_addresses":                tools.KeepSet("The 'Listen IPs' parameter specifies the IP addresses to listen to. Default is to listen on all interfaces (`[\"all\"]`).", setvalidator.SizeAtLeast(1)),
			"listen_port":                     tools.KeepInt("Port to listen on.", int64validator.Between(1, 65535)),
			"ip_version":                      tools.KeepString("Choose which IP versions are allowed, defaults to all. One of `all`, `ipv4`, `ipv6`.", stringvalidator.OneOf("all", "ipv4", "ipv6")),
			"bind_address":                    tools.KeepString("Specify the IPv4 address the server should bind to for outgoing connections. In most cases empty is fine."),
			"bind_address6":                   tools.KeepString("Specify the IPv6 address the server should bind to for outgoing connections. In most cases empty is fine."),
			"trusted_networks":                tools.KeepSet("The 'Trusted Networks' parameter specifies the list of trusted SMTP clients. In particular, trusted SMTP clients are allowed to relay mail through Postfix. Please use CIDR notation like 192.168.0.0/24. IPv6 addresses have to be in square brackets like [::1]/128."),
			"banner":                          tools.KeepString("The smtpd_banner parameter specifies the text that follows the 220 code in the SMTP server's greeting banner. Default is \"'System Hostname' ESMTP Postfix\"."),
			"message_size_limit":              tools.KeepInt("Set the max size for messages to accept, default is 51200000 Bytes which is 50MB. Values must be entered in Bytes."),
			"masquerade_domains":              tools.KeepSet("Masquerade internal domains to the outside. When you set example.com, the domain host.internal.example.com will be rewritten to example.com when mail leaves the system."),
			"tls_server_compatibility":        tools.KeepString("TLS version/cipher compatibility of the SMTP service. One of `modern`, `intermediate`, `old`.", stringvalidator.OneOf("modern", "intermediate", "old")),
			"tls_client_compatibility":        tools.KeepString("TLS version/cipher compatibility of the SMTP client. One of `modern`, `intermediate`, `old`.", stringvalidator.OneOf("modern", "intermediate", "old")),
			"tls_wrapper_mode":                tools.KeepBool("If enabled it allows you to use SMTPS."),
			"certificate":                     tools.KeepString("The `ref_id` of the `opnsense_trust_cert` to use when other servers want to do TLS with you. Empty means none."),
			"ca":                              tools.KeepString("The `ref_id` of the `opnsense_trust_ca` which signed your certificate. Empty means none."),
			"smtp_client_security":            tools.KeepString("`none` disables TLS for sending mail, `may` uses TLS when offered (opportunistic TLS), `encrypt` enforces TLS on all connections (not for Internet wide communication, as not every server supports TLS), `dane` enforces TLS if a TLSA record is published (opportunistic DANE, RFC 7672; needs a DNSSEC-capable resolver). One of `none`, `may`, `encrypt`, `dane`.", stringvalidator.OneOf("none", "may", "encrypt", "dane")),
			"smart_host":                      tools.KeepString("Set the IP address or FQDN where all outgoing mails are sent to."),
			"smtp_auth_enabled":               tools.KeepBool("Check this to enable authentication against your Smarthost."),
			"smtp_auth_username":              tools.KeepString("The username to use for SMTP authentication."),
			"smtp_auth_password":              tools.Sensitive(tools.KeepString("The password to use for SMTP authentication.")),
			"enforce_recipient_check":         tools.KeepBool("If you enable this, every entry in Recipients will be checked against. When there is no match mail will be rejected. Be aware that it does not matter if the action is \"OK\" or \"REJECT\". This setup allows you to run postfix in front of an internal system and already reject unsolicited mail at the border."),
			"advanced_helo_restrictions":      tools.KeepBool("Set `smtpd_helo_restrictions` to permit trusted networks and SASL users, then reject invalid, non-FQDN and unknown HELO hostnames."),
			"advanced_sender_restrictions":    tools.KeepBool("Set `smtpd_sender_restrictions` to permit trusted networks and SASL users, then reject non-FQDN senders and unknown sender domains."),
			"reject_unknown_client_hostname":  tools.KeepBool("Add `reject_unknown_client_hostname` to the recipient restrictions: reject clients whose IP address has no valid hostname."),
			"reject_non_fqdn_helo_hostname":   tools.KeepBool("Add `reject_non_fqdn_helo_hostname` to the recipient restrictions."),
			"reject_invalid_helo_hostname":    tools.KeepBool("Add `reject_invalid_helo_hostname` to the recipient restrictions."),
			"reject_unknown_helo_hostname":    tools.KeepBool("Add `reject_unknown_helo_hostname` to the recipient restrictions."),
			"reject_unauth_pipelining":        tools.KeepBool("Add `reject_unauth_pipelining` to the recipient restrictions."),
			"reject_unknown_sender_domain":    tools.KeepBool("This will reject mails from domains which do not exist."),
			"reject_unknown_recipient_domain": tools.KeepBool("Add `reject_unknown_recipient_domain` to the recipient restrictions: reject mail to domains which do not exist."),
			"reject_non_fqdn_sender":          tools.KeepBool("For example senders without a domain or only a hostname."),
			"reject_non_fqdn_recipient":       tools.KeepBool("For example recipients without a domain or only a hostname."),
			"permit_sasl_authenticated":       tools.KeepBool("Allow SASL authenticated senders to relay. Will also enable smtpd_sasl_auth."),
			"permit_tls_client_certs":         tools.KeepBool("Permit TLS client certificate authenticated users (`permit_tls_clientcerts`)."),
			"permit_trusted_networks":         tools.KeepBool("Permit clients in the trusted networks (`permit_mynetworks`)."),
			"reject_unauth_destination":       tools.KeepBool("Add `reject_unauth_destination` to the recipient restrictions, so the relay only accepts mail for its own domains. Disabling it makes an open relay for every permitted client."),
			"reject_unverified_recipient":     tools.KeepBool("Use Recipient Address Verification. Please keep in mind that this could put significant load onto the next server."),
			"delay_warning_time":              tools.KeepInt("Time until we send a notification to the sender if mail is delayed (in hours), `0` disables it.", int64validator.Between(0, 24)),
			"id":                              schema.StringAttribute{Computed: true, MarkdownDescription: "Always `postfix_settings`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*postfix.General, error) {
	return &postfix.General{
		Enabled:                      tools.BoolToString(d.Enabled.ValueBool()),
		MyHostname:                   d.Hostname.ValueString(),
		MyDomain:                     d.Domain.ValueString(),
		MyOrigin:                     d.Origin.ValueString(),
		InetInterfaces:               tools.SetToString(d.ListenAddresses, ","),
		InetPort:                     tools.Int64ToStringNegative(d.ListenPort.ValueInt64()),
		IPVersion:                    api.SelectedMap(d.IpVersion.ValueString()),
		BindAddress:                  d.BindAddress.ValueString(),
		BindAddress6:                 d.BindAddress6.ValueString(),
		MyNetworks:                   api.SelectedMapList(tools.SetToStringSlice(d.TrustedNetworks)),
		Banner:                       d.Banner.ValueString(),
		MessageSizeLimit:             tools.Int64ToStringNegative(d.MessageSizeLimit.ValueInt64()),
		MasqueradeDomains:            api.SelectedMapList(tools.SetToStringSlice(d.MasqueradeDomains)),
		TLSServerCompatibility:       api.SelectedMap(d.TLSServerCompatibility.ValueString()),
		TLSClientCompatibility:       api.SelectedMap(d.TLSClientCompatibility.ValueString()),
		TLSWrapperMode:               tools.BoolToString(d.TLSWrapperMode.ValueBool()),
		Certificate:                  api.SelectedMap(d.Certificate.ValueString()),
		CA:                           api.SelectedMap(d.Ca.ValueString()),
		SMTPClientSecurity:           api.SelectedMap(d.SmtpClientSecurity.ValueString()),
		Relayhost:                    d.SmartHost.ValueString(),
		SMTPAuthEnabled:              tools.BoolToString(d.SmtpAuthEnabled.ValueBool()),
		SMTPAuthUser:                 d.SmtpAuthUsername.ValueString(),
		SMTPAuthPassword:             d.SmtpAuthPassword.ValueString(),
		EnforceRecipientCheck:        tools.BoolToString(d.EnforceRecipientCheck.ValueBool()),
		ExtensiveHELORestrictions:    tools.BoolToString(d.AdvancedHeloRestrictions.ValueBool()),
		ExtensiveSenderRestrictions:  tools.BoolToString(d.AdvancedSenderRestrictions.ValueBool()),
		RejectUnknownClientHostname:  tools.BoolToString(d.RejectUnknownClientHostname.ValueBool()),
		RejectNonFQDNHELOHostname:    tools.BoolToString(d.RejectNonFqdnHeloHostname.ValueBool()),
		RejectInvalidHELOHostname:    tools.BoolToString(d.RejectInvalidHeloHostname.ValueBool()),
		RejectUnknownHELOHostname:    tools.BoolToString(d.RejectUnknownHeloHostname.ValueBool()),
		RejectUnauthPipelining:       tools.BoolToString(d.RejectUnauthPipelining.ValueBool()),
		RejectUnknownSenderDomain:    tools.BoolToString(d.RejectUnknownSenderDomain.ValueBool()),
		RejectUnknownRecipientDomain: tools.BoolToString(d.RejectUnknownRecipientDomain.ValueBool()),
		RejectNonFQDNSender:          tools.BoolToString(d.RejectNonFqdnSender.ValueBool()),
		RejectNonFQDNRecipient:       tools.BoolToString(d.RejectNonFqdnRecipient.ValueBool()),
		PermitSASLAuthenticated:      tools.BoolToString(d.PermitSaslAuthenticated.ValueBool()),
		PermitTLSClientCerts:         tools.BoolToString(d.PermitTLSClientCerts.ValueBool()),
		PermitMyNetworks:             tools.BoolToString(d.PermitTrustedNetworks.ValueBool()),
		RejectUnauthDestination:      tools.BoolToString(d.RejectUnauthDestination.ValueBool()),
		RejectUnverifiedRecipient:    tools.BoolToString(d.RejectUnverifiedRecipient.ValueBool()),
		DelayWarningTime:             tools.Int64ToString(d.DelayWarningTime.ValueInt64()),
	}, nil
}

func convertSettingsStructToSchema(d *postfix.General) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		Enabled:  types.BoolValue(tools.StringToBool(d.Enabled)),
		Hostname: types.StringValue(d.MyHostname),
		Domain:   types.StringValue(d.MyDomain),
		Origin:   types.StringValue(d.MyOrigin),
		// Postfix also accepts spaces between the addresses.
		ListenAddresses:              tools.StringSliceToSet(strings.FieldsFunc(d.InetInterfaces, func(r rune) bool { return r == ',' || r == ' ' })),
		ListenPort:                   types.Int64Value(tools.StringToInt64(d.InetPort)),
		IpVersion:                    types.StringValue(string(d.IPVersion)),
		BindAddress:                  types.StringValue(d.BindAddress),
		BindAddress6:                 types.StringValue(d.BindAddress6),
		TrustedNetworks:              tools.StringSliceToSet(d.MyNetworks),
		Banner:                       types.StringValue(d.Banner),
		MessageSizeLimit:             types.Int64Value(tools.StringToInt64(d.MessageSizeLimit)),
		MasqueradeDomains:            tools.StringSliceToSet(d.MasqueradeDomains),
		TLSServerCompatibility:       types.StringValue(string(d.TLSServerCompatibility)),
		TLSClientCompatibility:       types.StringValue(string(d.TLSClientCompatibility)),
		TLSWrapperMode:               types.BoolValue(tools.StringToBool(d.TLSWrapperMode)),
		Certificate:                  types.StringValue(string(d.Certificate)),
		Ca:                           types.StringValue(string(d.CA)),
		SmtpClientSecurity:           types.StringValue(string(d.SMTPClientSecurity)),
		SmartHost:                    types.StringValue(d.Relayhost),
		SmtpAuthEnabled:              types.BoolValue(tools.StringToBool(d.SMTPAuthEnabled)),
		SmtpAuthUsername:             types.StringValue(d.SMTPAuthUser),
		SmtpAuthPassword:             types.StringValue(d.SMTPAuthPassword),
		EnforceRecipientCheck:        types.BoolValue(tools.StringToBool(d.EnforceRecipientCheck)),
		AdvancedHeloRestrictions:     types.BoolValue(tools.StringToBool(d.ExtensiveHELORestrictions)),
		AdvancedSenderRestrictions:   types.BoolValue(tools.StringToBool(d.ExtensiveSenderRestrictions)),
		RejectUnknownClientHostname:  types.BoolValue(tools.StringToBool(d.RejectUnknownClientHostname)),
		RejectNonFqdnHeloHostname:    types.BoolValue(tools.StringToBool(d.RejectNonFQDNHELOHostname)),
		RejectInvalidHeloHostname:    types.BoolValue(tools.StringToBool(d.RejectInvalidHELOHostname)),
		RejectUnknownHeloHostname:    types.BoolValue(tools.StringToBool(d.RejectUnknownHELOHostname)),
		RejectUnauthPipelining:       types.BoolValue(tools.StringToBool(d.RejectUnauthPipelining)),
		RejectUnknownSenderDomain:    types.BoolValue(tools.StringToBool(d.RejectUnknownSenderDomain)),
		RejectUnknownRecipientDomain: types.BoolValue(tools.StringToBool(d.RejectUnknownRecipientDomain)),
		RejectNonFqdnSender:          types.BoolValue(tools.StringToBool(d.RejectNonFQDNSender)),
		RejectNonFqdnRecipient:       types.BoolValue(tools.StringToBool(d.RejectNonFQDNRecipient)),
		PermitSaslAuthenticated:      types.BoolValue(tools.StringToBool(d.PermitSASLAuthenticated)),
		PermitTLSClientCerts:         types.BoolValue(tools.StringToBool(d.PermitTLSClientCerts)),
		PermitTrustedNetworks:        types.BoolValue(tools.StringToBool(d.PermitMyNetworks)),
		RejectUnauthDestination:      types.BoolValue(tools.StringToBool(d.RejectUnauthDestination)),
		RejectUnverifiedRecipient:    types.BoolValue(tools.StringToBool(d.RejectUnverifiedRecipient)),
		DelayWarningTime:             types.Int64Value(max(0, tools.StringToInt64(d.DelayWarningTime))), // empty and 0 both disable it
		Id:                           types.StringValue(settingsID),
	}, nil
}
