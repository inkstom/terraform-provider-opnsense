package freeradius

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ldapGroupDefinition is opnsense_freeradius_ldap_group.
// The plugin's add answers without a UUID; CreateLdapGroup finds it by searching.
var ldapGroupDefinition = generic.Definition[freeradius.LdapGroup, ldapGroupResourceModel]{
	ServiceName: "freeradius",
	TypeName:    "ldap_group",

	ResourceSchema:   ldapGroupResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ldapGroupResourceSchema(), "id"),

	FromModel: convertLDAPGroupSchemaToStruct,
	ToModel:   convertLDAPGroupStructToSchema,

	GetID: func(m *ldapGroupResourceModel) types.String { return m.Id },
	SetID: func(m *ldapGroupResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *freeradius.LdapGroup) (string, error) {
		return c.Freeradius().CreateLdapGroup(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*freeradius.LdapGroup, error) {
		return c.Freeradius().GetLdapGroup(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *freeradius.LdapGroup) error {
		return c.Freeradius().UpdateLdapGroup(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Freeradius().DeleteLdapGroup(ctx, id)
	},
}
