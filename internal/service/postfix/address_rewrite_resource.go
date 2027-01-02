package postfix

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/postfix"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// addressRewriteDefinition is opnsense_postfix_address_rewrite.
var addressRewriteDefinition = generic.Definition[postfix.Address, addressRewriteResourceModel]{
	ServiceName: "postfix",
	TypeName:    "address_rewrite",

	ResourceSchema:   addressRewriteResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(addressRewriteResourceSchema(), "id"),

	FromModel: convertAddressRewriteSchemaToStruct,
	ToModel:   convertAddressRewriteStructToSchema,

	GetID: func(m *addressRewriteResourceModel) types.String { return m.Id },
	SetID: func(m *addressRewriteResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *postfix.Address) (string, error) {
		return c.Postfix().AddAddress(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*postfix.Address, error) {
		return c.Postfix().GetAddress(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *postfix.Address) error {
		return c.Postfix().UpdateAddress(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Postfix().DeleteAddress(ctx, id)
	},
}
