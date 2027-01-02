package freeradius

import (
	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type realmResourceModel struct {
	Enabled    types.Bool   `tfsdk:"enabled"`
	Name       types.String `tfsdk:"name"`
	AuthPool   types.String `tfsdk:"auth_pool"`
	AcctPool   types.String `tfsdk:"acct_pool"`
	StripRealm types.Bool   `tfsdk:"strip_realm"`

	Id types.String `tfsdk:"id"`
}

func realmResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A FreeRADIUS proxy realm (Services > FreeRADIUS > Proxy > Realms). Requires the `os-freeradius` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":     tools.OptBool("This will enable or disable the proxy config.", true),
			"name":        schema.StringAttribute{MarkdownDescription: "Set the name of Realm.", Required: true},
			"auth_pool":   optString("Name of the home server pool for authentication.", ""),
			"acct_pool":   optString("Name of the home server pool for accounting, if used.", ""),
			"strip_realm": tools.OptBool("Strip the realm name off an incoming User-Name that matches the realm, and use the stripped user name for matches.", true),
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the realm.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertRealmSchemaToStruct(d *realmResourceModel) (*freeradius.Realm, error) {
	return &freeradius.Realm{
		Enabled:  tools.BoolToString(d.Enabled.ValueBool()),
		Name:     d.Name.ValueString(),
		AuthPool: d.AuthPool.ValueString(),
		AcctPool: d.AcctPool.ValueString(),
		NoStrip:  tools.BoolToString(!d.StripRealm.ValueBool()),
	}, nil
}

func convertRealmStructToSchema(d *freeradius.Realm) (*realmResourceModel, error) {
	return &realmResourceModel{
		Enabled:    types.BoolValue(tools.StringToBool(d.Enabled)),
		Name:       types.StringValue(d.Name),
		AuthPool:   types.StringValue(d.AuthPool),
		AcctPool:   types.StringValue(d.AcctPool),
		StripRealm: types.BoolValue(!tools.StringToBool(d.NoStrip)),
	}, nil
}
