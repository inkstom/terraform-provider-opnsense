package nginx

import (
	"github.com/browningluke/opnsense-go/pkg/nginx"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type tlsFingerprintResourceModel struct {
	Description types.String `tfsdk:"description"`
	UserAgent   types.String `tfsdk:"user_agent"`
	Trusted     types.Bool   `tfsdk:"trusted"`
	Curves      types.String `tfsdk:"curves"`
	Ciphers     types.String `tfsdk:"ciphers"`

	Id types.String `tfsdk:"id"`
}

func tlsFingerprintResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A TLS client fingerprint nginx uses to detect man-in-the-middle attacks (Services > Nginx > Configuration > TLS Fingerprints). Requires the `os-nginx` plugin.",
		Attributes: map[string]schema.Attribute{
			"description": schema.StringAttribute{MarkdownDescription: "Enter a useful description for your entry.", Required: true},
			"user_agent":  schema.StringAttribute{MarkdownDescription: "User Agent.", Required: true},
			"trusted":     tools.OptBool("If you check this box, this entry will be added to the configuration of trusted fingerprints.", false),
			"curves":      optString("Enter a list of elliptic curves supported by the client in a standard configuration in OpenSSL syntax (curve1:curve2:0x0001).", ""),
			"ciphers":     schema.StringAttribute{MarkdownDescription: "Enter a list of elliptic curves supported by the client in a standard configuration in OpenSSL syntax (cipher1:cipher2:0x0001).", Required: true},
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the tls fingerprint.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertTlsFingerprintSchemaToStruct(d *tlsFingerprintResourceModel) (*nginx.TlsFingerprint, error) {
	return &nginx.TlsFingerprint{
		Description: d.Description.ValueString(),
		UserAgent:   d.UserAgent.ValueString(),
		Trusted:     tools.BoolToString(d.Trusted.ValueBool()),
		Curves:      d.Curves.ValueString(),
		Ciphers:     d.Ciphers.ValueString(),
	}, nil
}

func convertTlsFingerprintStructToSchema(d *nginx.TlsFingerprint) (*tlsFingerprintResourceModel, error) {
	return &tlsFingerprintResourceModel{
		Description: types.StringValue(d.Description),
		UserAgent:   types.StringValue(d.UserAgent),
		Trusted:     types.BoolValue(tools.StringToBool(d.Trusted)),
		Curves:      types.StringValue(d.Curves),
		Ciphers:     types.StringValue(d.Ciphers),
	}, nil
}
