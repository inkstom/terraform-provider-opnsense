package freeradius

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// clientDefinition is opnsense_freeradius_client.
// The plugin's add answers without a UUID; CreateClient finds it by searching.
var clientDefinition = generic.Definition[freeradius.Client, clientResourceModel]{
	ServiceName: "freeradius",
	TypeName:    "client",

	ResourceSchema:   clientResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(clientResourceSchema(), "id"),

	FromModel: convertClientSchemaToStruct,
	ToModel:   convertClientStructToSchema,

	GetID: func(m *clientResourceModel) types.String { return m.Id },
	SetID: func(m *clientResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *freeradius.Client) (string, error) {
		return c.Freeradius().CreateClient(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*freeradius.Client, error) {
		return c.Freeradius().GetClient(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *freeradius.Client) error {
		return c.Freeradius().UpdateClient(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Freeradius().DeleteClient(ctx, id)
	},
}
