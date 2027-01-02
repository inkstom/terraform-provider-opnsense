package freeradius

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// homeServerDefinition is opnsense_freeradius_home_server.
// The plugin's add answers without a UUID; CreateHomeServer finds it by searching.
var homeServerDefinition = generic.Definition[freeradius.HomeServer, homeServerResourceModel]{
	ServiceName: "freeradius",
	TypeName:    "home_server",

	ResourceSchema:   homeServerResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(homeServerResourceSchema(), "id"),

	FromModel: convertHomeServerSchemaToStruct,
	ToModel:   convertHomeServerStructToSchema,

	GetID: func(m *homeServerResourceModel) types.String { return m.Id },
	SetID: func(m *homeServerResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *freeradius.HomeServer) (string, error) {
		return c.Freeradius().CreateHomeServer(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*freeradius.HomeServer, error) {
		return c.Freeradius().GetHomeServer(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *freeradius.HomeServer) error {
		return c.Freeradius().UpdateHomeServer(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Freeradius().DeleteHomeServer(ctx, id)
	},
}
