package proxy

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/proxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// remoteBlacklistDefinition is opnsense_web_proxy_remote_blacklist.
var remoteBlacklistDefinition = generic.Definition[proxy.RemoteBlacklist, remoteBlacklistResourceModel]{
	ServiceName: "web_proxy",
	TypeName:    "remote_blacklist",

	ResourceSchema:   remoteBlacklistResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(remoteBlacklistResourceSchema(), "id"),

	FromModel: convertRemoteBlacklistSchemaToStruct,
	ToModel:   convertRemoteBlacklistStructToSchema,

	GetID: func(m *remoteBlacklistResourceModel) types.String { return m.Id },
	SetID: func(m *remoteBlacklistResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *proxy.RemoteBlacklist) (string, error) {
		return c.Proxy().AddRemoteBlacklist(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*proxy.RemoteBlacklist, error) {
		return c.Proxy().GetRemoteBlacklist(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *proxy.RemoteBlacklist) error {
		return c.Proxy().UpdateRemoteBlacklist(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Proxy().DeleteRemoteBlacklist(ctx, id)
	},
}
