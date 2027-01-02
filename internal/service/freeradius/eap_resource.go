package freeradius

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// eapDefinition is opnsense_freeradius_eap, a singleton: the generic package
// turns create into an import hint and delete into a state-only removal.
var eapDefinition = generic.Definition[freeradius.Eap, eapResourceModel]{
	ServiceName: "freeradius",
	TypeName:    "eap",

	ResourceSchema:   eapResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(eapResourceSchema()),

	FromModel: convertEAPSchemaToStruct,
	ToModel:   convertEAPStructToSchema,

	GetID: func(*eapResourceModel) types.String { return types.StringValue(eapID) },
	SetID: func(m *eapResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*freeradius.Eap, error) {
		result, err := c.Freeradius().EapGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Eap, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, s *freeradius.Eap) error {
		res, err := c.Freeradius().EapSet(ctx, s)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the FreeRADIUS eap settings: %+v", res)
		}
		return nil
	},
	Reconfigure: func(ctx context.Context, c opnsense.Client) error {
		return c.Freeradius().Client().ReconfigureService(ctx, "/freeradius/service/reconfigure")
	},
}
