package tailscale

import (
	"context"
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/opnsense-go/pkg/tailscale"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const authenticationID = "tailscale_authentication"

type authenticationResourceModel struct {
	LoginServer types.String `tfsdk:"login_server"`
	PreAuthKey  types.String `tfsdk:"pre_auth_key"`

	Id types.String `tfsdk:"id"`
}

func authenticationResourceSchema() schema.Schema {
	preAuthKey := tools.KeepString("Use a non-reusable auth key and disable expiration (optional). If not specified use AuthURL from Status page. " +
		"`\"\"` removes it. OPNsense stores the key in plain text and returns it from the API, so it is kept in state (marked sensitive).")
	preAuthKey.Sensitive = true

	return schema.Schema{
		MarkdownDescription: "Tailscale authentication (VPN > Tailscale > Authentication). Requires the `os-tailscale` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + authenticationID + "\"`); " +
			"destroying it only removes it from state. Tailscale uses the key at its next start while `opnsense_tailscale_settings` has it enabled.",
		Attributes: map[string]schema.Attribute{
			"login_server": tools.KeepString("Base URL of login (control) server. The plugin default is `https://controlplane.tailscale.com`.", stringvalidator.LengthAtLeast(1)),
			"pre_auth_key": preAuthKey,
			"id":           tools.SingletonID(authenticationID),
		},
	}
}

// authenticationDefinition is opnsense_tailscale_authentication.
var authenticationDefinition = generic.Definition[tailscale.Authentication, authenticationResourceModel]{
	ServiceName: "tailscale",
	TypeName:    "authentication",

	ResourceSchema:   authenticationResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(authenticationResourceSchema()),

	FromModel: func(d *authenticationResourceModel) (*tailscale.Authentication, error) {
		return &tailscale.Authentication{LoginServer: d.LoginServer.ValueString(), PreAuthKey: d.PreAuthKey.ValueString()}, nil
	},
	ToModel: func(d *tailscale.Authentication) (*authenticationResourceModel, error) {
		return &authenticationResourceModel{
			LoginServer: types.StringValue(d.LoginServer),
			PreAuthKey:  types.StringValue(d.PreAuthKey),
			Id:          types.StringValue(authenticationID),
		}, nil
	},

	GetID: func(*authenticationResourceModel) types.String { return types.StringValue(authenticationID) },
	SetID: func(m *authenticationResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*tailscale.Authentication, error) {
		result, err := c.Tailscale().AuthenticationGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Authentication, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, a *tailscale.Authentication) error {
		res, err := c.Tailscale().AuthenticationSet(ctx, a)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the Tailscale authentication: %+v", res)
		}
		return nil
	},
	Reconfigure: reconfigure,
}
