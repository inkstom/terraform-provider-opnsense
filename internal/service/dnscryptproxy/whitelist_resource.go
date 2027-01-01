package dnscryptproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/dnscryptproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// whitelistDefinition is opnsense_dnscrypt_proxy_whitelist.
var whitelistDefinition = generic.Definition[dnscryptproxy.Whitelist, whitelistResourceModel]{
	ServiceName: "dnscrypt_proxy",
	TypeName:    "whitelist",

	ResourceSchema:   whitelistResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(whitelistResourceSchema(), "id"),

	FromModel: convertWhitelistSchemaToStruct,
	ToModel:   convertWhitelistStructToSchema,

	GetID: func(m *whitelistResourceModel) types.String { return m.Id },
	SetID: func(m *whitelistResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *dnscryptproxy.Whitelist) (string, error) {
		return c.Dnscryptproxy().AddWhitelist(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*dnscryptproxy.Whitelist, error) {
		return c.Dnscryptproxy().GetWhitelist(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *dnscryptproxy.Whitelist) error {
		return c.Dnscryptproxy().UpdateWhitelist(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Dnscryptproxy().DeleteWhitelist(ctx, id)
	},
}
