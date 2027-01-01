package ipsec

import (
	"context"
	"fmt"
	"sort"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/ipsec"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// authRemoteResourceModel describes the resource data model.
type authRemoteResourceModel struct {
	Enabled         types.String `tfsdk:"enabled"`
	IPsecConnection types.String `tfsdk:"ipsec_connection"`
	Round           types.String `tfsdk:"round"`
	Authentication  types.String `tfsdk:"authentication"`
	AuthId          types.String `tfsdk:"auth_id"`
	EAPId           types.String `tfsdk:"eap_id"`
	Certificates    types.Set    `tfsdk:"certificates"`
	PublicKeys      types.Set    `tfsdk:"public_keys"`
	Groups          types.Set    `tfsdk:"groups"`
	CACertificates  types.Set    `tfsdk:"ca_certificates"`
	Description     types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func authRemoteResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "IPsec AuthRemote Resources are used for phase 1 authentication of IPsec VPN connections.",

		Attributes: map[string]schema.Attribute{
			"enabled": schema.StringAttribute{
				MarkdownDescription: "Enable or disable the AuthRemote Resource.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("1"),
			},
			"ipsec_connection": schema.StringAttribute{
				MarkdownDescription: "The parent connection UUID.",
				Required:            true,
			},
			"round": schema.StringAttribute{
				MarkdownDescription: "Authentication round for the AuthRemote Resource.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("1"),
			},
			"authentication": schema.StringAttribute{
				MarkdownDescription: "Authentication method for the AuthRemote Resource.",
				Required:            true,
			},
			"auth_id": schema.StringAttribute{
				MarkdownDescription: "IKE identity to use for authentication round. When using certificate authentication the IKE identity must be contained in the certificate, either as the subject DN or as a subjectAltName (the identity will default to the certificate's subject DN if not specified). Refer to https://docs.strongswan.org/docs/5.9/config/identityParsing.html for details on how identities are parsed and may be configured. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"eap_id": schema.StringAttribute{
				MarkdownDescription: "Client EAP-Identity to use in EAP-Identity exchange and the EAP method. If set to `%any` the EAP-Identity method will be used to ask the client for an EAP identity. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"certificates": schema.SetAttribute{
				ElementType:         types.StringType,
				MarkdownDescription: "List of certificates for the AuthRemote Resource.",
				Optional:            true,
			},
			"public_keys": schema.SetAttribute{
				ElementType:         types.StringType,
				MarkdownDescription: "List of public keys for the AuthRemote Resource.",
				Optional:            true,
			},
			"groups": schema.SetAttribute{
				ElementType:         types.StringType,
				MarkdownDescription: "List of group memberships to require. The client must prove membership to at least one of the specified groups. Values are local group GIDs (e.g. `opnsense_auth_group.x.gid`); OPNsense offers this for EAP RADIUS. Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"ca_certificates": schema.SetAttribute{
				ElementType:         types.StringType,
				MarkdownDescription: "List of certificate authority candidates to use for authentication. Values are CA reference IDs (`opnsense_trust_ca.x.ref_id`). Defaults to `[]`.",
				Optional:            true,
				Computed:            true,
				Default:             setdefault.StaticValue(tools.EmptySetValue(types.StringType)),
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description for the AuthRemote Resource.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				Description: "UUID of the resource.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func authRemoteDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "IPsec AuthRemote Resources are used for phase 1 authentication of IPsec VPN connections.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the resource.",
				Required:            true,
			},
			"enabled": dschema.StringAttribute{
				MarkdownDescription: "Enable or disable the AuthRemote Resource.",
				Computed:            true,
			},
			"ipsec_connection": dschema.StringAttribute{
				MarkdownDescription: "Connection ID for the AuthRemote Resource.",
				Computed:            true,
			},
			"round": dschema.StringAttribute{
				MarkdownDescription: "Authentication round for the AuthRemote Resource.",
				Computed:            true,
			},
			"authentication": dschema.StringAttribute{
				MarkdownDescription: "Authentication method for the AuthRemote Resource.",
				Computed:            true,
			},
			"auth_id": dschema.StringAttribute{
				MarkdownDescription: "IKE identity to use for authentication round. When using certificate authentication the IKE identity must be contained in the certificate, either as the subject DN or as a subjectAltName (the identity will default to the certificate's subject DN if not specified). Refer to https://docs.strongswan.org/docs/5.9/config/identityParsing.html for details on how identities are parsed and may be configured.",
				Computed:            true,
			},
			"eap_id": dschema.StringAttribute{
				MarkdownDescription: "Client EAP-Identity to use in EAP-Identity exchange and the EAP method. If set to `%any` the EAP-Identity method will be used to ask the client for an EAP identity.",
				Computed:            true,
			},
			"certificates": dschema.SetAttribute{
				ElementType:         types.StringType,
				MarkdownDescription: "List of certificates for the AuthRemote Resource.",
				Computed:            true,
			},
			"public_keys": dschema.SetAttribute{
				ElementType:         types.StringType,
				MarkdownDescription: "List of public keys for the AuthRemote Resource.",
				Computed:            true,
			},
			"groups": dschema.SetAttribute{
				ElementType:         types.StringType,
				MarkdownDescription: "List of group memberships to require. The client must prove membership to at least one of the specified groups. Values are local group GIDs (e.g. `opnsense_auth_group.x.gid`); OPNsense offers this for EAP RADIUS.",
				Computed:            true,
			},
			"ca_certificates": dschema.SetAttribute{
				ElementType:         types.StringType,
				MarkdownDescription: "List of certificate authority candidates to use for authentication. Values are CA reference IDs (`opnsense_trust_ca.x.ref_id`).",
				Computed:            true,
			},
			"description": dschema.StringAttribute{
				MarkdownDescription: "Optional description for the AuthRemote Resource.",
				Computed:            true,
			},
		},
	}
}

func convertAuthRemoteSchemaToStruct(d *authRemoteResourceModel) (*ipsec.IPsecAuthRemote, error) {
	var certificatesList []string
	d.Certificates.ElementsAs(context.Background(), &certificatesList, false)
	sort.Strings(certificatesList)

	var publicKeysList []string
	d.PublicKeys.ElementsAs(context.Background(), &publicKeysList, false)
	sort.Strings(publicKeysList)

	groups := api.SelectedMapList(tools.SetToStringSlice(d.Groups))
	caCertificates := api.SelectedMapList(tools.SetToStringSlice(d.CACertificates))

	return &ipsec.IPsecAuthRemote{
		Enabled:        d.Enabled.ValueString(),
		Connection:     api.SelectedMap(d.IPsecConnection.ValueString()),
		Round:          d.Round.ValueString(),
		Authentication: api.SelectedMap(d.Authentication.ValueString()),
		Id:             d.AuthId.ValueString(),
		EAPId:          d.EAPId.ValueString(),
		Certificates:   api.SelectedMapList(certificatesList),
		PublicKeys:     api.SelectedMapList(publicKeysList),
		Groups:         &groups,
		CACertificates: &caCertificates,
		Description:    d.Description.ValueString(),
	}, nil
}

func convertAuthRemoteStructToSchema(d *ipsec.IPsecAuthRemote) (*authRemoteResourceModel, error) {
	// Convert Set fields
	certificates, diag := types.SetValueFrom(context.TODO(), types.StringType, d.Certificates)
	if diag.HasError() {
		return nil, fmt.Errorf("error converting certificates: %v", diag)
	}
	publicKeys, diag := types.SetValueFrom(context.TODO(), types.StringType, d.PublicKeys)
	if diag.HasError() {
		return nil, fmt.Errorf("error converting public keys: %v", diag)
	}

	return &authRemoteResourceModel{
		Enabled:         types.StringValue(d.Enabled),
		IPsecConnection: types.StringValue(d.Connection.String()),
		Round:           types.StringValue(d.Round),
		Authentication:  types.StringValue(d.Authentication.String()),
		AuthId:          types.StringValue(d.Id),
		EAPId:           types.StringValue(d.EAPId),
		Certificates:    certificates,
		PublicKeys:      publicKeys,
		Groups:          tools.StringSliceToSet(derefList(d.Groups)),
		CACertificates:  tools.StringSliceToSet(derefList(d.CACertificates)),
		Description:     types.StringValue(d.Description),
		Id:              types.StringValue(""), // ID will be set after creation
	}, nil
}

// derefList reads an optional client list; nil (field absent) reads as empty.
func derefList(l *api.SelectedMapList) []string {
	if l == nil {
		return nil
	}
	return *l
}
