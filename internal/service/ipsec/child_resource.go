package ipsec

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/inkstom/opnsense-go/pkg/ipsec"
	"github.com/inkstom/opnsense-go/pkg/opnsense"
	"github.com/inkstom/terraform-provider-opnsense/internal/provider/generic"
)

// childDefinition is opnsense_ipsec_child.
var childDefinition = generic.Definition[ipsec.IPsecChild, childResourceModel]{
	ServiceName: "ipsec",
	TypeName:    "child",

	ResourceSchema:   childResourceSchema(),
	DataSourceSchema: childDataSourceSchema(),

	FromModel: convertChildSchemaToStruct,
	ToModel:   convertChildStructToSchema,

	GetID: func(m *childResourceModel) types.String { return m.Id },
	SetID: func(m *childResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *ipsec.IPsecChild) (string, error) {
		return c.Ipsec().AddIPsecChild(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*ipsec.IPsecChild, error) {
		return c.Ipsec().GetIPsecChild(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *ipsec.IPsecChild) error {
		return c.Ipsec().UpdateIPsecChild(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Ipsec().DeleteIPsecChild(ctx, id)
	},
}
