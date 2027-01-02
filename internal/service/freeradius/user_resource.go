package freeradius

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/inkstom/opnsense-go/pkg/freeradius"
	"github.com/inkstom/opnsense-go/pkg/opnsense"
	"github.com/inkstom/terraform-provider-opnsense/internal/provider/generic"
	"github.com/inkstom/terraform-provider-opnsense/internal/tools"
)

// userDefinition is opnsense_freeradius_user.
// The plugin's add answers without a UUID; CreateUser finds it by searching.
var userDefinition = generic.Definition[freeradius.User, userResourceModel]{
	ServiceName: "freeradius",
	TypeName:    "user",

	ResourceSchema:   userResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(userResourceSchema(), "id"),

	FromModel: convertUserSchemaToStruct,
	ToModel:   convertUserStructToSchema,

	GetID: func(m *userResourceModel) types.String { return m.Id },
	SetID: func(m *userResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *freeradius.User) (string, error) {
		return c.Freeradius().CreateUser(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*freeradius.User, error) {
		return c.Freeradius().GetUser(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *freeradius.User) error {
		return c.Freeradius().UpdateUser(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Freeradius().DeleteUser(ctx, id)
	},
}
