package freeradius

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dhcpLeaseDefinition is opnsense_freeradius_dhcp_lease.
var dhcpLeaseDefinition = generic.Definition[freeradius.Lease, dhcpLeaseResourceModel]{
	ServiceName: "freeradius",
	TypeName:    "dhcp_lease",

	ResourceSchema:   dhcpLeaseResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(dhcpLeaseResourceSchema(), "id"),

	FromModel: convertDHCPLeaseSchemaToStruct,
	ToModel:   convertDHCPLeaseStructToSchema,

	GetID: func(m *dhcpLeaseResourceModel) types.String { return m.Id },
	SetID: func(m *dhcpLeaseResourceModel, id types.String) { m.Id = id },

	Create: func(ctx context.Context, c opnsense.Client, v *freeradius.Lease) (string, error) {
		return c.Freeradius().AddLease(ctx, v)
	},
	Read: func(ctx context.Context, c opnsense.Client, id string) (*freeradius.Lease, error) {
		return c.Freeradius().GetLease(ctx, id)
	},
	Update: func(ctx context.Context, c opnsense.Client, id string, v *freeradius.Lease) error {
		return c.Freeradius().UpdateLease(ctx, id, v)
	},
	Delete: func(ctx context.Context, c opnsense.Client, id string) error {
		return c.Freeradius().DeleteLease(ctx, id)
	},
}
