package netsnmp

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/netsnmp"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type userResourceModel struct {
	Enabled       types.Bool   `tfsdk:"enabled"`
	Username      types.String `tfsdk:"username"`
	Password      types.String `tfsdk:"password"`
	EncryptionKey types.String `tfsdk:"encryption_key"`
	WriteAccess   types.Bool   `tfsdk:"write_access"`

	Id types.String `tfsdk:"id"`
}

func userResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "An SNMPv3 user (Services > Net-SNMP > SNMPv3 Users). OPNsense stores the password and encryption key in plain text and returns them from the API. Requires the `os-net-snmp` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":        tools.OptBool("This will enable or disable the user account.", true),
			"username":       schema.StringAttribute{MarkdownDescription: "Set the unique username for the user.", Required: true, Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^[0-9a-zA-Z._\-]{1,64}$`), "must be 1 to 64 characters of 0-9a-zA-Z._-")}},
			"password":       schema.StringAttribute{MarkdownDescription: "Set the password for the user. Minimum is 8 characters.", Required: true, Sensitive: true, Validators: []validator.String{stringvalidator.LengthBetween(8, 64)}},
			"encryption_key": schema.StringAttribute{MarkdownDescription: "Set the encryption key to secure the connection between client and this host. Minimum is 8 characters.", Required: true, Sensitive: true, Validators: []validator.String{stringvalidator.LengthBetween(8, 64)}},
			"write_access":   tools.OptBool("This will enable write access in addition to read-only.", false),
			"id":             schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the user.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertUserSchemaToStruct(d *userResourceModel) (*netsnmp.User, error) {
	return &netsnmp.User{
		Enabled:   tools.BoolToString(d.Enabled.ValueBool()),
		Username:  d.Username.ValueString(),
		Password:  d.Password.ValueString(),
		EncKey:    d.EncryptionKey.ValueString(),
		ReadWrite: tools.BoolToString(d.WriteAccess.ValueBool()),
	}, nil
}

func convertUserStructToSchema(d *netsnmp.User) (*userResourceModel, error) {
	return &userResourceModel{
		Enabled:       types.BoolValue(tools.StringToBool(d.Enabled)),
		Username:      types.StringValue(d.Username),
		Password:      types.StringValue(d.Password),
		EncryptionKey: types.StringValue(d.EncKey),
		WriteAccess:   types.BoolValue(tools.StringToBool(d.ReadWrite)),
	}, nil
}
