package udpbroadcastrelay

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/udpbroadcastrelay"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// relayDefinition is opnsense_udp_broadcast_relay. TypeName is empty because
// the type name is opnsense_udp_broadcast_relay. The plugin reloads the relays
// itself on every write, so there is no Reconfigure.
var relayDefinition = generic.Definition[udpbroadcastrelay.Relay, relayResourceModel]{
	ServiceName: "udp_broadcast_relay",

	ResourceSchema:   relayResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(relayResourceSchema(), "id"),

	FromModel: convertRelaySchemaToStruct,
	ToModel:   convertRelayStructToSchema,

	GetID: func(m *relayResourceModel) types.String { return m.Id },
	SetID: func(m *relayResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, r *udpbroadcastrelay.Relay) (string, error) {
		return c.Udpbroadcastrelay().AddRelay(ctx, r)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*udpbroadcastrelay.Relay, error) {
		return c.Udpbroadcastrelay().GetRelay(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, r *udpbroadcastrelay.Relay) error {
		return c.Udpbroadcastrelay().UpdateRelay(ctx, id, r)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Udpbroadcastrelay().DeleteRelay(ctx, id)
	},
}
