package freeradius

import (
	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ldapGroupResourceModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	GroupDN types.String `tfsdk:"group_dn"`
	Vlan    types.Int64  `tfsdk:"vlan"`

	Id types.String `tfsdk:"id"`
}

func ldapGroupResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A VLAN assignment for members of an LDAP group (Services > FreeRADIUS > LDAP Group). Requires the `os-freeradius` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":  tools.OptBool("This will enable or disable the LDAP group.", true),
			"group_dn": schema.StringAttribute{MarkdownDescription: "The complete LDAP DN.", Required: true},
			"vlan":     optInt("VLAN ID for the specific LDAP group. `-1` leaves it empty.", -1, int64validator.Any(int64validator.OneOf(-1), int64validator.Between(1, 4096))),
			"id":       schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the LDAP group.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertLDAPGroupSchemaToStruct(d *ldapGroupResourceModel) (*freeradius.LdapGroup, error) {
	return &freeradius.LdapGroup{
		Enabled:       tools.BoolToString(d.Enabled.ValueBool()),
		LdapGroupName: d.GroupDN.ValueString(),
		Vlan:          tools.Int64ToStringNegative(d.Vlan.ValueInt64()),
	}, nil
}

func convertLDAPGroupStructToSchema(d *freeradius.LdapGroup) (*ldapGroupResourceModel, error) {
	return &ldapGroupResourceModel{
		Enabled: types.BoolValue(tools.StringToBool(d.Enabled)),
		GroupDN: types.StringValue(d.LdapGroupName),
		Vlan:    types.Int64Value(tools.StringToInt64(d.Vlan)),
	}, nil
}
