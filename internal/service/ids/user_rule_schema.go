package ids

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/ids"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type userRuleResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Source      types.String `tfsdk:"source"`
	Destination types.String `tfsdk:"destination"`
	Fingerprint types.String `tfsdk:"fingerprint"`
	Action      types.String `tfsdk:"action"`
	Bypass      types.Bool   `tfsdk:"bypass"`
	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

func userRuleResourceSchema() schema.Schema {
	optString := func(desc string, validators ...validator.String) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: desc + " Defaults to `\"\"`.", Optional: true, Computed: true,
			Default: stringdefault.StaticString(""), Validators: validators}
	}
	return schema.Schema{
		MarkdownDescription: "Intrusion detection user defined rule (Services > Intrusion Detection > Administration > User defined). " +
			"OPNsense writes each enabled rule to `OPNsense.rules` as `<action> ip <source> any -> <destination> any` with the description as " +
			"message; a fingerprint turns it into a `tls` rule on the certificate fingerprint. Rules are numbered by position (SID `4294967294` " +
			"for the first, counting down), so a rule's SID changes when an earlier rule is deleted. " +
			"Applying runs the IDS reconfigure, like the web UI's Apply button.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this fingerprint rule. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"source":      optString("Set the source IP or network to match. Leave this field empty for using \"any\"."),
			"destination": optString("Set the destination IP or network to match. Leave this field empty for using \"any\"."),
			"fingerprint": optString("The SSL fingerprint, for example \"B5:E1:B3:70:5E:7C:FF:EB:92:C4:29:E5:5B:AC:2F:AE:70:17:E9:9E\".",
				stringvalidator.RegexMatches(regexp.MustCompile(`^([0-9a-fA-F:]{59})?$`), "must be a 59 character long hex value")),
			"action": schema.StringAttribute{
				MarkdownDescription: "Set action to perform here, only used when in IPS mode. One of `alert`, `drop`, `pass`. Defaults to `\"alert\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("alert"),
				Validators:          []validator.String{stringvalidator.OneOf("alert", "drop", "pass")},
			},
			"bypass": schema.BoolAttribute{
				MarkdownDescription: "Set bypass keyword. Increases traffic throughput. Suricata reads a packet, decodes it, checks it in the flow table. " +
					"If the corresponding flow is local bypassed then it simply skips all streaming, detection and output and the packet goes " +
					"directly out in IDS mode and to verdict in IPS mode. Defaults to `false`.",
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description of the rule, used as its Suricata message (`msg`).",
				Required:            true,
				// OPNsense copies the description into msg:"..." without escaping, so these would break the rule.
				Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^[^";\\]+$`),
					`must not be empty or contain ", ; or \ (OPNsense does not escape them in the Suricata rule)`)},
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the rule.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertUserRuleSchemaToStruct(d *userRuleResourceModel) (*ids.UserRule, error) {
	return &ids.UserRule{
		Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
		Source:      d.Source.ValueString(),
		Destination: d.Destination.ValueString(),
		Fingerprint: d.Fingerprint.ValueString(),
		Action:      api.SelectedMap(d.Action.ValueString()),
		Bypass:      tools.BoolToString(d.Bypass.ValueBool()),
		Description: d.Description.ValueString(),
	}, nil
}

func convertUserRuleStructToSchema(d *ids.UserRule) (*userRuleResourceModel, error) {
	return &userRuleResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Enabled)),
		Source:      types.StringValue(d.Source),
		Destination: types.StringValue(d.Destination),
		Fingerprint: types.StringValue(d.Fingerprint),
		Action:      types.StringValue(d.Action.String()),
		Bypass:      types.BoolValue(tools.StringToBool(d.Bypass)),
		Description: types.StringValue(d.Description),
	}, nil
}
