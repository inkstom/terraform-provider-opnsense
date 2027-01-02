package freeradius

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpPoolDefinition is opnsense_freeradius_dhcp_pool.
var dhcpPoolDefinition = generic.Definition[freeradius.Dhcp, dhcpPoolResourceModel]{
	ServiceName: "freeradius",
	TypeName:    "dhcp_pool",

	ResourceSchema:   dhcpPoolResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(dhcpPoolResourceSchema(), "id"),

	FromModel: convertDHCPPoolSchemaToStruct,
	ToModel:   convertDHCPPoolStructToSchema,

	GetID: func(m *dhcpPoolResourceModel) types.String { return m.Id },
	SetID: func(m *dhcpPoolResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *freeradius.Dhcp) (string, error) {
		return c.Freeradius().AddDhcp(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*freeradius.Dhcp, error) {
		return c.Freeradius().GetDhcp(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *freeradius.Dhcp) error {
		return c.Freeradius().UpdateDhcp(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Freeradius().DeleteDhcp(ctx, id)
	},
}
