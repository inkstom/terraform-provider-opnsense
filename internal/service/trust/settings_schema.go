package trust

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/trust"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type settingsResourceModel struct {
	Id                      types.String `tfsdk:"id"`
	StoreIntermediateCerts  types.Bool   `tfsdk:"store_intermediate_certs"`
	InstallCrls             types.Bool   `tfsdk:"install_crls"`
	FetchCrls               types.Bool   `tfsdk:"fetch_crls"`
	EnableLegacySect        types.Bool   `tfsdk:"enable_legacy_sect"`
	EnableConfigConstraints types.Bool   `tfsdk:"enable_config_constraints"`
	CipherString            types.Set    `tfsdk:"cipher_string"`
	Ciphersuites            types.Set    `tfsdk:"ciphersuites"`
	SignatureAlgorithms     types.Set    `tfsdk:"signature_algorithms"`
	Groups                  types.Set    `tfsdk:"groups"`
	MinProtocol             types.String `tfsdk:"min_protocol"`
	MinProtocolDTLS         types.String `tfsdk:"min_protocol_dtls"`
}

func settingsResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Manages Trust global settings (TLS cipher policy, CRL handling, OpenSSL legacy mode). This is a singleton resource that manages existing upstream configuration.\n\n" +
			"**Important:** This resource must be imported before it can be managed:\n" +
			"```bash\n" +
			"terraform import opnsense_trust_settings.settings trust_settings\n" +
			"```\n\n" +
			"After importing, you can manage the configuration with `terraform apply`. " +
			"Running `terraform destroy` will remove the resource from state but will NOT modify the upstream configuration.",

		Version: 1,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Always set to `trust_settings`. Use this value when importing: `terraform import opnsense_trust_settings.settings trust_settings`",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"store_intermediate_certs": schema.BoolAttribute{
				MarkdownDescription: "When enabled, intermediate CA certificates are stored in the system trust store. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"install_crls": schema.BoolAttribute{
				MarkdownDescription: "When enabled, fetched CRLs are automatically installed into the system trust store. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"fetch_crls": schema.BoolAttribute{
				MarkdownDescription: "When enabled, a cron job periodically fetches CRLs from distribution points embedded in certificates. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"enable_legacy_sect": schema.BoolAttribute{
				MarkdownDescription: "When enabled, the OpenSSL legacy provider section is active (enables older algorithms such as MD4, DES). Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"enable_config_constraints": schema.BoolAttribute{
				MarkdownDescription: "When enabled, OpenSSL policy constraints are enforced. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"cipher_string": schema.SetAttribute{
				MarkdownDescription: "Set of TLS cipher names to allow (OpenSSL cipher-suite identifiers, e.g. `TLS_AES_256_GCM_SHA384`). When empty, OPNsense applies its built-in safe default set.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
			},
			// Unset keeps the value stored in OPNsense.
			"ciphersuites": tlsSetAttribute("Sets the available ciphersuites for TLSv1.3 (OpenSSL names, e.g. `TLS_AES_256_GCM_SHA384`). Empty uses the OpenSSL defaults."),
			"signature_algorithms": tlsSetAttribute("Sets the available SignatureAlgorithms. Any of `ECDSA+SHA256`, `ECDSA+SHA384`, `ECDSA+SHA512`, `ed25519:ed448`, `rsa_pss_pss_sha256`, `rsa_pss_pss_sha384`, `rsa_pss_pss_sha512`, `rsa_pss_rsae_sha256`, `rsa_pss_rsae_sha384`, `rsa_pss_rsae_sha512`, `RSA+SHA256`, `RSA+SHA384`, `RSA+SHA512`, `ECDSA+SHA224`, `RSA+SHA224`. Empty uses the OpenSSL defaults.",
				setvalidator.ValueStringsAre(stringvalidator.OneOf("ECDSA+SHA256", "ECDSA+SHA384", "ECDSA+SHA512", "ed25519:ed448", "rsa_pss_pss_sha256", "rsa_pss_pss_sha384", "rsa_pss_pss_sha512", "rsa_pss_rsae_sha256", "rsa_pss_rsae_sha384", "rsa_pss_rsae_sha512", "RSA+SHA256", "RSA+SHA384", "RSA+SHA512", "ECDSA+SHA224", "RSA+SHA224"))),
			"groups": tlsSetAttribute("DHGroups / Curves: limit the default set of built-in curves to be used when using the standard openssl configuration (OpenSSL names, e.g. `X25519`). Empty uses the OpenSSL defaults."),
			"min_protocol": schema.StringAttribute{
				MarkdownDescription: "Sets the minimum supported SSL or TLS version. One of `TLSv1`, `TLSv1.1`, `TLSv1.2`, `TLSv1.3`, or `\"\"` for the OpenSSL default.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Validators:          []validator.String{stringvalidator.OneOf("", "TLSv1", "TLSv1.1", "TLSv1.2", "TLSv1.3")},
			},
			"min_protocol_dtls": schema.StringAttribute{
				MarkdownDescription: "Sets the minimum supported DTLS version, when configuring `min_protocol` and leaving this empty, DTLS will be disabled. One of `DTLSv1`, `DTLSv1.1` (before OPNsense 26.7.1), `DTLSv1.2` (OPNsense 26.7.1 and later), or `\"\"`.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Validators:          []validator.String{stringvalidator.OneOf("", "DTLSv1", "DTLSv1.1", "DTLSv1.2")},
			},
		},
	}
}

func tlsSetAttribute(description string, v ...validator.Set) schema.SetAttribute {
	return schema.SetAttribute{
		MarkdownDescription: description,
		Optional:            true,
		Computed:            true,
		ElementType:         types.StringType,
		PlanModifiers:       []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
		Validators:          v,
	}
}

func settingsDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Reads Trust global settings from the upstream system.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Always set to `trust_settings`.",
			},
			"store_intermediate_certs": dschema.BoolAttribute{
				MarkdownDescription: "Whether intermediate CA certificates are stored in the system trust store.",
				Computed:            true,
			},
			"install_crls": dschema.BoolAttribute{
				MarkdownDescription: "Whether fetched CRLs are automatically installed.",
				Computed:            true,
			},
			"fetch_crls": dschema.BoolAttribute{
				MarkdownDescription: "Whether the periodic CRL fetch cron job is enabled.",
				Computed:            true,
			},
			"enable_legacy_sect": dschema.BoolAttribute{
				MarkdownDescription: "Whether the OpenSSL legacy provider section is active.",
				Computed:            true,
			},
			"enable_config_constraints": dschema.BoolAttribute{
				MarkdownDescription: "Whether OpenSSL policy constraints are enforced.",
				Computed:            true,
			},
			"cipher_string": dschema.SetAttribute{
				MarkdownDescription: "Set of allowed TLS cipher names.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"ciphersuites":         dschema.SetAttribute{MarkdownDescription: "The available ciphersuites for TLSv1.3.", Computed: true, ElementType: types.StringType},
			"signature_algorithms": dschema.SetAttribute{MarkdownDescription: "The available SignatureAlgorithms.", Computed: true, ElementType: types.StringType},
			"groups":               dschema.SetAttribute{MarkdownDescription: "The DH groups / curves in use.", Computed: true, ElementType: types.StringType},
			"min_protocol":         dschema.StringAttribute{MarkdownDescription: "The minimum supported SSL or TLS version.", Computed: true},
			"min_protocol_dtls":    dschema.StringAttribute{MarkdownDescription: "The minimum supported DTLS version.", Computed: true},
		},
	}
}

func convertSettingsSchemaToStruct(d *settingsResourceModel) (*trust.TrustSettings, error) {
	return &trust.TrustSettings{
		StoreIntermediateCerts:  tools.BoolToString(d.StoreIntermediateCerts.ValueBool()),
		InstallCrls:             tools.BoolToString(d.InstallCrls.ValueBool()),
		FetchCrls:               tools.BoolToString(d.FetchCrls.ValueBool()),
		EnableLegacySect:        tools.BoolToString(d.EnableLegacySect.ValueBool()),
		EnableConfigConstraints: tools.BoolToString(d.EnableConfigConstraints.ValueBool()),
		CipherString:            api.SelectedMapList(tools.SetToStringSlice(d.CipherString)),
		Ciphersuites:            setPtr(d.Ciphersuites),
		SignatureAlgorithms:     setPtr(d.SignatureAlgorithms),
		Groups:                  setPtr(d.Groups),
		MinProtocol:             selectedMapPtr(d.MinProtocol),
		MinProtocolDTLS:         selectedMapPtr(d.MinProtocolDTLS),
	}, nil
}

func convertSettingsStructToSchema(d *trust.TrustSettings) (*settingsResourceModel, error) {
	return &settingsResourceModel{
		StoreIntermediateCerts:  types.BoolValue(tools.StringToBool(d.StoreIntermediateCerts)),
		InstallCrls:             types.BoolValue(tools.StringToBool(d.InstallCrls)),
		FetchCrls:               types.BoolValue(tools.StringToBool(d.FetchCrls)),
		EnableLegacySect:        types.BoolValue(tools.StringToBool(d.EnableLegacySect)),
		EnableConfigConstraints: types.BoolValue(tools.StringToBool(d.EnableConfigConstraints)),
		CipherString:            tools.StringSliceToSet(d.CipherString),
		Ciphersuites:            tools.StringSliceToSet(deref(d.Ciphersuites)),
		SignatureAlgorithms:     tools.StringSliceToSet(deref(d.SignatureAlgorithms)),
		Groups:                  tools.StringSliceToSet(deref(d.Groups)),
		MinProtocol:             types.StringValue(string(deref(d.MinProtocol))),
		MinProtocolDTLS:         types.StringValue(string(deref(d.MinProtocolDTLS))),
	}, nil
}

// setPtr and selectedMapPtr leave the OPNsense value alone for null or unknown
// (unset); an empty set or "" clears it.
func setPtr(v types.Set) *api.SelectedMapList {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	l := api.SelectedMapList(tools.SetToStringSlice(v))
	return &l
}

func selectedMapPtr(v types.String) *api.SelectedMap {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	m := api.SelectedMap(v.ValueString())
	return &m
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}
