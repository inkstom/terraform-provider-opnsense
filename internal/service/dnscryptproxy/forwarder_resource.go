package dnscryptproxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/dnscryptproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// forwarderDefinition is opnsense_dnscrypt_proxy_forwarder.
var forwarderDefinition = generic.Definition[dnscryptproxy.Forward, forwarderResourceModel]{
	ServiceName: "dnscrypt_proxy",
	TypeName:    "forwarder",

	ResourceSchema:   forwarderResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(forwarderResourceSchema(), "id"),

	FromModel: convertForwarderSchemaToStruct,
	ToModel:   convertForwarderStructToSchema,

	GetID: func(m *forwarderResourceModel) types.String { return m.Id },
	SetID: func(m *forwarderResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *dnscryptproxy.Forward) (string, error) {
		return c.Dnscryptproxy().AddForward(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*dnscryptproxy.Forward, error) {
		return c.Dnscryptproxy().GetForward(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *dnscryptproxy.Forward) error {
		return c.Dnscryptproxy().UpdateForward(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Dnscryptproxy().DeleteForward(ctx, id)
	},
}
