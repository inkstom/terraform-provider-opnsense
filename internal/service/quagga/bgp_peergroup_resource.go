package quagga

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/quagga"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// bgpPeerGroupDefinition is opnsense_quagga_bgp_peergroup.
var bgpPeerGroupDefinition = generic.Definition[quagga.BGPPeerGroup, bgpPeerGroupResourceModel]{
	ServiceName: "quagga",
	TypeName:    "bgp_peergroup",

	ResourceSchema:   bgpPeerGroupResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(bgpPeerGroupResourceSchema(), "id"),

	FromModel: convertBGPPeerGroupSchemaToStruct,
	ToModel:   convertBGPPeerGroupStructToSchema,

	GetID: func(m *bgpPeerGroupResourceModel) types.String { return m.Id },
	SetID: func(m *bgpPeerGroupResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *quagga.BGPPeerGroup) (string, error) {
		return c.Quagga().AddBGPPeerGroup(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*quagga.BGPPeerGroup, error) {
		return c.Quagga().GetBGPPeerGroup(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *quagga.BGPPeerGroup) error {
		return c.Quagga().UpdateBGPPeerGroup(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Quagga().DeleteBGPPeerGroup(ctx, id)
	},
}
