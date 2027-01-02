package freeradius

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// homeServerPoolDefinition is opnsense_freeradius_home_server_pool.
// The plugin's add answers without a UUID; CreateHomeServerPool finds it by searching.
var homeServerPoolDefinition = generic.Definition[freeradius.HomeServerPool, homeServerPoolResourceModel]{
	ServiceName: "freeradius",
	TypeName:    "home_server_pool",

	ResourceSchema:   homeServerPoolResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(homeServerPoolResourceSchema(), "id"),

	FromModel: convertHomeServerPoolSchemaToStruct,
	ToModel:   convertHomeServerPoolStructToSchema,

	GetID: func(m *homeServerPoolResourceModel) types.String { return m.Id },
	SetID: func(m *homeServerPoolResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *freeradius.HomeServerPool) (string, error) {
		return c.Freeradius().CreateHomeServerPool(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*freeradius.HomeServerPool, error) {
		return c.Freeradius().GetHomeServerPool(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *freeradius.HomeServerPool) error {
		return c.Freeradius().UpdateHomeServerPool(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Freeradius().DeleteHomeServerPool(ctx, id)
	},
}
