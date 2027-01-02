package freeradius

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// realmDefinition is opnsense_freeradius_realm.
// The plugin's add answers without a UUID; CreateRealm finds it by searching.
var realmDefinition = generic.Definition[freeradius.Realm, realmResourceModel]{
	ServiceName: "freeradius",
	TypeName:    "realm",

	ResourceSchema:   realmResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(realmResourceSchema(), "id"),

	FromModel: convertRealmSchemaToStruct,
	ToModel:   convertRealmStructToSchema,

	GetID: func(m *realmResourceModel) types.String { return m.Id },
	SetID: func(m *realmResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *freeradius.Realm) (string, error) {
		return c.Freeradius().CreateRealm(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*freeradius.Realm, error) {
		return c.Freeradius().GetRealm(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *freeradius.Realm) error {
		return c.Freeradius().UpdateRealm(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Freeradius().DeleteRealm(ctx, id)
	},
}
