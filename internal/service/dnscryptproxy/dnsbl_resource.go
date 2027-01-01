package dnscryptproxy

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/dnscryptproxy"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dnsblDefinition is opnsense_dnscrypt_proxy_dnsbl, a singleton: the generic package
// turns create into an import hint and delete into a state-only removal.
var dnsblDefinition = generic.Definition[dnscryptproxy.Dnsbl, dnsblResourceModel]{
	ServiceName: "dnscrypt_proxy",
	TypeName:    "dnsbl",

	ResourceSchema:   dnsblResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(dnsblResourceSchema()),

	FromModel: convertDnsblSchemaToStruct,
	ToModel:   convertDnsblStructToSchema,

	GetID: func(*dnsblResourceModel) types.String { return types.StringValue(dnsblID) },
	SetID: func(m *dnsblResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*dnscryptproxy.Dnsbl, error) {
		result, err := c.Dnscryptproxy().DnsblGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Dnsbl, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *dnscryptproxy.Dnsbl) error {
		res, err := c.Dnscryptproxy().DnsblSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the DNSCrypt-Proxy dnsbl settings: %+v", res)
		}
		return nil
	},
	// Like the GUI: download the selected lists, then restart the service.
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		if _, err := c.Dnscryptproxy().ServiceDnsbl(ctx); err != nil {
			return err
		}
		return c.Dnscryptproxy().Client().ReconfigureService(ctx, "/dnscryptproxy/service/reconfigure")
	},
}
