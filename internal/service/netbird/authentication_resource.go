package netbird

import (
	"context"
	"fmt"
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/netbird"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/browningluke/terraform-provider-opnsense/internal/provider/generic"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const authenticationID = "netbird_authentication"

type authenticationResourceModel struct {
	ManagementURL     types.String `tfsdk:"management_url"`
	SetupKeyWO        types.String `tfsdk:"setup_key_wo"`
	SetupKeyWOVersion types.Int64  `tfsdk:"setup_key_wo_version"`

	Id types.String `tfsdk:"id"`
}

func authenticationResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "NetBird authentication (VPN > NetBird > Authentication). Requires the `os-netbird` plugin. " +
			"This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"" + authenticationID + "\"`); " +
			"destroying it only removes it from state. It only stores the values: connecting (the GUI's Connect button, `authentication/up`) is an action the provider does not run.",
		Attributes: map[string]schema.Attribute{
			"management_url": tools.KeepString("Base URL of the management service. The plugin default is `https://api.netbird.io`.", stringvalidator.LengthAtLeast(1)),
			"setup_key_wo": schema.StringAttribute{
				MarkdownDescription: "Set the authentication setup key (XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX), as a write-only value that Terraform never stores in the plan or state. " +
					"OPNsense never returns it, and keeps the stored key when none is sent, so removing this attribute does not clear it (the API has no way to). " +
					"Terraform only sends it when the resource is updated, so change `setup_key_wo_version` to send a new key. Requires Terraform 1.11 or later.",
				Optional:   true,
				Sensitive:  true,
				WriteOnly:  true,
				Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`), "must be a NetBird setup key (UUID format)")},
			},
			"setup_key_wo_version": schema.Int64Attribute{
				MarkdownDescription: "Any number; change it to send `setup_key_wo` again.",
				Optional:            true,
				Validators:          []validator.Int64{int64validator.AlsoRequires(path.MatchRoot("setup_key_wo"))},
			},
			"id": tools.SingletonID(authenticationID),
		},
	}
}

// authenticationDefinition is opnsense_netbird_authentication.
var authenticationDefinition = generic.Definition[netbird.Authentication, authenticationResourceModel]{
	ServiceName: "netbird",
	TypeName:    "authentication",

	ResourceSchema:   authenticationResourceSchema(),
	DataSourceSchema: tools.DataSourceSchemaFromResource(authenticationResourceSchema()),

	// An empty setupKey leaves the stored key alone (UpdateOnlyTextField).
	FromModel: func(d *authenticationResourceModel) (*netbird.Authentication, error) {
		return &netbird.Authentication{ManagementURL: d.ManagementURL.ValueString(), SetupKey: d.SetupKeyWO.ValueString()}, nil
	},
	ToModel: func(d *netbird.Authentication) (*authenticationResourceModel, error) {
		return &authenticationResourceModel{
			ManagementURL:     types.StringValue(d.ManagementURL),
			SetupKeyWO:        types.StringNull(),
			SetupKeyWOVersion: types.Int64Null(),
			Id:                types.StringValue(authenticationID),
		}, nil
	},
	// OPNsense doesn't store the version; keep it from prior.
	MergeWriteOnly: func(prior, read *authenticationResourceModel) {
		if prior != nil {
			read.SetupKeyWOVersion = prior.SetupKeyWOVersion
		}
	},

	GetID: func(*authenticationResourceModel) types.String { return types.StringValue(authenticationID) },
	SetID: func(m *authenticationResourceModel, id types.String) { m.Id = id },

	Read: func(ctx context.Context, c opnsense.Client, _ string) (*netbird.Authentication, error) {
		result, err := c.Netbird().AuthenticationGet(ctx)
		if err != nil {
			return nil, err
		}
		return &result.Authentication, nil
	},
	Update: func(ctx context.Context, c opnsense.Client, _ string, a *netbird.Authentication) error {
		res, err := c.Netbird().AuthenticationSet(ctx, a)
		if err != nil {
			return err
		}
		if res != nil && res.Result != "saved" {
			return fmt.Errorf("OPNsense did not save the NetBird authentication: %+v", res)
		}
		return nil
	},
}
