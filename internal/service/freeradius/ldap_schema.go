package freeradius

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const ldapID = "freeradius_ldap"

type ldapResourceModel struct {
	InnerTunnel         types.Bool   `tfsdk:"inner_tunnel"`
	Protocol            types.String `tfsdk:"protocol"`
	Server              types.String `tfsdk:"server"`
	ServerPort          types.Int64  `tfsdk:"server_port"`
	Certificate         types.String `tfsdk:"certificate"`
	StartTLS            types.Bool   `tfsdk:"start_tls"`
	BindUser            types.String `tfsdk:"bind_user"`
	BindPassword        types.String `tfsdk:"bind_password"`
	BaseDN              types.String `tfsdk:"base_dn"`
	UserFilter          types.String `tfsdk:"user_filter"`
	GroupFilter         types.String `tfsdk:"group_filter"`
	GroupMembershipMode types.String `tfsdk:"group_membership_mode"`

	Id types.String `tfsdk:"id"`
}

func ldapResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "FreeRADIUS LDAP settings (Services > FreeRADIUS > LDAP). OPNsense returns the bind password in plain text. LDAP is used only while `ldap_enabled` is set in `opnsense_freeradius_settings`. Requires the `os-freeradius` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"freeradius_ldap\"`); destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"inner_tunnel":          tools.KeepBool("This enables LDAP authentication in inner-tunnel configuration. This is needed for protocols requiring encrypted authentication like 802.1X."),
			"protocol":              tools.KeepString("Set the protocol to use. One of `LDAP`, `LDAPS`.", stringvalidator.OneOf("LDAP", "LDAPS")),
			"server":                tools.KeepString("Set the hostname or IP address to connect to."),
			"server_port":           tools.KeepInt("Set the port to connect. `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 65535))),
			"certificate":           tools.KeepString("The `ref_id` of the `opnsense_trust_cert` to use to connect."),
			"start_tls":             tools.KeepBool("Use STARTTLS."),
			"bind_user":             tools.KeepString("Username to bind to LDAP, same format as in Base DN."),
			"bind_password":         tools.Sensitive(tools.KeepString("Password for the bind user.")),
			"base_dn":               tools.KeepString("Set the Base DN in format dc=example,dc=domain,dc=com."),
			"user_filter":           tools.KeepString("Set the filter to search for users, for Active Directory change uid to samaccountname."),
			"group_filter":          tools.KeepString("Filter for group objects, should match all available group objects a user might be a member of."),
			"group_membership_mode": tools.KeepString("How FreeRADIUS checks LDAP group membership. Use \"member filter\" for Active Directory or Samba 4 with nested groups (uses LDAP_MATCHING_RULE_IN_CHAIN OID for transitive lookup). One of `attribute`, `filter`.", stringvalidator.OneOf("attribute", "filter")),
			"id":                    schema.StringAttribute{Computed: true, MarkdownDescription: "Always `freeradius_ldap`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertLDAPSchemaToStruct(d *ldapResourceModel) (*freeradius.Ldap, error) {
	return &freeradius.Ldap{
		InnerTunnel:         tools.BoolToString(d.InnerTunnel.ValueBool()),
		Protocol:            api.SelectedMap(d.Protocol.ValueString()),
		Server:              d.Server.ValueString(),
		ServerPort:          tools.Int64ToStringNegative(d.ServerPort.ValueInt64()),
		LdapCert:            api.SelectedMap(d.Certificate.ValueString()),
		LdapStartTls:        tools.BoolToString(d.StartTLS.ValueBool()),
		Identity:            d.BindUser.ValueString(),
		Password:            d.BindPassword.ValueString(),
		BaseDN:              d.BaseDN.ValueString(),
		UserFilter:          d.UserFilter.ValueString(),
		GroupFilter:         d.GroupFilter.ValueString(),
		GroupMembershipMode: api.SelectedMap(d.GroupMembershipMode.ValueString()),
	}, nil
}

func convertLDAPStructToSchema(d *freeradius.Ldap) (*ldapResourceModel, error) {
	return &ldapResourceModel{
		InnerTunnel:         types.BoolValue(tools.StringToBool(d.InnerTunnel)),
		Protocol:            types.StringValue(string(d.Protocol)),
		Server:              types.StringValue(d.Server),
		ServerPort:          types.Int64Value(tools.StringToInt64(d.ServerPort)),
		Certificate:         types.StringValue(string(d.LdapCert)),
		StartTLS:            types.BoolValue(tools.StringToBool(d.LdapStartTls)),
		BindUser:            types.StringValue(d.Identity),
		BindPassword:        types.StringValue(d.Password),
		BaseDN:              types.StringValue(d.BaseDN),
		UserFilter:          types.StringValue(d.UserFilter),
		GroupFilter:         types.StringValue(d.GroupFilter),
		GroupMembershipMode: types.StringValue(string(d.GroupMembershipMode)),
		Id:                  types.StringValue(ldapID),
	}, nil
}
