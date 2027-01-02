package freeradius

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// avpairDefinition is opnsense_freeradius_avpair.
var avpairDefinition = generic.Definition[freeradius.Avpair, avpairResourceModel]{
	ServiceName: "freeradius",
	TypeName:    "avpair",

	ResourceSchema:   avpairResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(avpairResourceSchema(), "id"),

	FromModel: convertAvpairSchemaToStruct,
	ToModel:   convertAvpairStructToSchema,

	GetID: func(m *avpairResourceModel) types.String { return m.Id },
	SetID: func(m *avpairResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *freeradius.Avpair) (string, error) {
		return c.Freeradius().AddAvpair(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*freeradius.Avpair, error) {
		return c.Freeradius().GetAvpair(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *freeradius.Avpair) error {
		return c.Freeradius().UpdateAvpair(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Freeradius().DeleteAvpair(ctx, id)
	},
}
