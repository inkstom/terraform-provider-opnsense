package netsnmp

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/netsnmp"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// userDefinition is opnsense_snmp_user.
var userDefinition = generic.Definition[netsnmp.User, userResourceModel]{
	ServiceName: "snmp",
	TypeName:    "user",

	ResourceSchema:   userResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(userResourceSchema(), "id"),

	FromModel: convertUserSchemaToStruct,
	ToModel:   convertUserStructToSchema,

	GetID: func(m *userResourceModel) types.String { return m.Id },
	SetID: func(m *userResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *netsnmp.User) (string, error) {
		return c.Netsnmp().AddUser(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*netsnmp.User, error) {
		return c.Netsnmp().GetUser(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *netsnmp.User) error {
		return c.Netsnmp().UpdateUser(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Netsnmp().DeleteUser(ctx, id)
	},
}
