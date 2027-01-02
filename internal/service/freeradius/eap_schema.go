package freeradius

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const eapID = "freeradius_eap"

type eapResourceModel struct {
	DefaultEAPType     types.String `tfsdk:"default_eap_type"`
	DefaultEAPTTLSType types.String `tfsdk:"default_eap_ttls_type"`
	EllipticCurve      types.String `tfsdk:"elliptic_curve"`
	OwnCertificates    types.Bool   `tfsdk:"own_certificates"`
	CACertificates     types.Set    `tfsdk:"ca_certificates"`
	Certificate        types.String `tfsdk:"certificate"`
	PWDEnabled         types.Bool   `tfsdk:"pwd_enabled"`
	PWDServerID        types.String `tfsdk:"pwd_server_id"`
	CRL                types.String `tfsdk:"crl"`
	CheckTLSCommonName types.Bool   `tfsdk:"check_tls_common_name"`
	TLSMinVersion      types.String `tfsdk:"tls_min_version"`
	TLSMaxVersion      types.String `tfsdk:"tls_max_version"`

	Id types.String `tfsdk:"id"`
}

func eapResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "FreeRADIUS EAP settings (Services > FreeRADIUS > EAP). Requires the `os-freeradius` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"freeradius_eap\"`); destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"default_eap_type":      tools.KeepString("Set the default EAP type. One of `md5`, `pwd`, `mschapv2`, `peap`, `tls`, `ttls`.", stringvalidator.OneOf("md5", "pwd", "mschapv2", "peap", "tls", "ttls")),
			"default_eap_ttls_type": tools.KeepString("EAP method used inside the EAP-TTLS tunnel, applied only when the client starts an EAP conversation inside the tunnel. Non-EAP inner methods such as PAP or MSCHAPv2 are handled by the inner-tunnel virtual server and are not affected by this setting. Choose GTC for EAP-TTLS-GTC against an LDAP backend. Available from OPNsense 26.7 (os-freeradius 1.10.3); older versions ignore it. One of `md5`, `gtc`, `mschapv2`, `tls`.", stringvalidator.OneOf("md5", "gtc", "mschapv2", "tls")),
			"elliptic_curve":        tools.KeepString("Set the Elliptical cryptography configuration. One of `prime256v1`, `secp384r1`.", stringvalidator.OneOf("prime256v1", "secp384r1")),
			"own_certificates":      tools.KeepBool("This will activate certificate based authentication (EAP-TLS) and validation (EAP-TTLS). Please choose CA and Certificate below and do not forget to roll out certificates to the clients. If you do not enable this, default installation certificate will be used."),
			"ca_certificates":       tools.KeepSet("The `ref_id` of each `opnsense_trust_ca` trusted to issue client certificates for authentication."),
			"certificate":           tools.KeepString("The `ref_id` of the `opnsense_trust_cert` the RADIUS service should use. Empty uses the default installation certificate."),
			"pwd_enabled":           tools.KeepBool("This enables EAP-PWD authentication."),
			"pwd_server_id":         tools.KeepString("EAP-PWD server ID."),
			"crl":                   tools.KeepString("Reference ID (`refid`) of the CRL to check. Restart the service with every change to the CRL."),
			"check_tls_common_name": tools.KeepBool("Checks that the username given by the user matches the Common-Name of the certificate."),
			"tls_min_version":       tools.KeepString("Set minimum TLS version. Please be aware that every version below 1.2 is considered as insecure. One of `1.0`, `1.1`, `1.2`, `1.3`.", stringvalidator.OneOf("1.0", "1.1", "1.2", "1.3")),
			"tls_max_version":       tools.KeepString("Set maximum TLS version. Use 1.2 to avoid TLS 1.3 for legacy clients. One of `1.0`, `1.1`, `1.2`, `1.3`.", stringvalidator.OneOf("1.0", "1.1", "1.2", "1.3")),
			"id":                    schema.StringAttribute{Computed: true, MarkdownDescription: "Always `freeradius_eap`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertEAPSchemaToStruct(d *eapResourceModel) (*freeradius.Eap, error) {
	return &freeradius.Eap{
		DefaultEAPType:     api.SelectedMap(d.DefaultEAPType.ValueString()),
		DefaultEAPTTLSType: api.SelectedMap(d.DefaultEAPTTLSType.ValueString()),
		EllipticCurve:      api.SelectedMap(d.EllipticCurve.ValueString()),
		EnableClientCert:   tools.BoolToString(d.OwnCertificates.ValueBool()),
		CA:                 api.SelectedMapList(tools.SetToStringSlice(d.CACertificates)),
		Certificate:        api.SelectedMap(d.Certificate.ValueString()),
		EnablePwd:          tools.BoolToString(d.PWDEnabled.ValueBool()),
		PwdServerID:        d.PWDServerID.ValueString(),
		CRL:                api.SelectedMap(d.CRL.ValueString()),
		CheckTLSNames:      tools.BoolToString(d.CheckTLSCommonName.ValueBool()),
		TLSMinVersion:      api.SelectedMap(d.TLSMinVersion.ValueString()),
		TLSMaxVersion:      api.SelectedMap(d.TLSMaxVersion.ValueString()),
	}, nil
}

func convertEAPStructToSchema(d *freeradius.Eap) (*eapResourceModel, error) {
	return &eapResourceModel{
		DefaultEAPType:     types.StringValue(string(d.DefaultEAPType)),
		DefaultEAPTTLSType: types.StringValue(string(d.DefaultEAPTTLSType)),
		EllipticCurve:      types.StringValue(string(d.EllipticCurve)),
		OwnCertificates:    types.BoolValue(tools.StringToBool(d.EnableClientCert)),
		CACertificates:     tools.StringSliceToSet(d.CA),
		Certificate:        types.StringValue(string(d.Certificate)),
		PWDEnabled:         types.BoolValue(tools.StringToBool(d.EnablePwd)),
		PWDServerID:        types.StringValue(d.PwdServerID),
		CRL:                types.StringValue(string(d.CRL)),
		CheckTLSCommonName: types.BoolValue(tools.StringToBool(d.CheckTLSNames)),
		TLSMinVersion:      types.StringValue(string(d.TLSMinVersion)),
		TLSMaxVersion:      types.StringValue(string(d.TLSMaxVersion)),
		Id:                 types.StringValue(eapID),
	}, nil
}
