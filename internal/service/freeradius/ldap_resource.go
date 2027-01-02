package freeradius

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ldapDefinition is opnsense_freeradius_ldap, a singleton: the generic package
// turns create into an import hint and delete into a state-only removal.
var ldapDefinition = generic.Definition[freeradius.Ldap, ldapResourceModel]{
	ServiceName: "freeradius",
	TypeName:    "ldap",

	ResourceSchema:   ldapResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(ldapResourceSchema()),

	FromModel: convertLDAPSchemaToStruct,
	ToModel:   convertLDAPStructToSchema,

	GetID: func(*ldapResourceModel) types.String { return types.StringValue(ldapID) },
	SetID: func(m *ldapResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*freeradius.Ldap, error) {
		result, err := c.Freeradius().LdapGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Ldap, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *freeradius.Ldap) error {
		res, err := c.Freeradius().LdapSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the FreeRADIUS ldap settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Freeradius().Client().ReconfigureService(ctx, "/freeradius/service/reconfigure")
	},
}
