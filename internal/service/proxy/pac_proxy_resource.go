package proxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/proxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// pacProxyDefinition is opnsense_web_proxy_pac_proxy.
var pacProxyDefinition = generic.Definition[proxy.PacProxy, pacProxyResourceModel]{
	ServiceName: "web_proxy",
	TypeName:    "pac_proxy",

	ResourceSchema:   pacProxyResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(pacProxyResourceSchema(), "id"),

	FromModel: convertPacProxySchemaToStruct,
	ToModel:   convertPacProxyStructToSchema,

	GetID: func(m *pacProxyResourceModel) types.String { return m.Id },
	SetID: func(m *pacProxyResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *proxy.PacProxy) (string, error) {
		return c.Proxy().AddPacProxy(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*proxy.PacProxy, error) {
		return c.Proxy().GetPacProxy(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *proxy.PacProxy) error {
		return c.Proxy().UpdatePacProxy(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Proxy().DeletePacProxy(ctx, id)
	},
}
