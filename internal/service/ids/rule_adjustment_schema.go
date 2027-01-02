package ids

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/ids"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ruleAdjustmentResourceModel struct {
	SID     types.Int64  `tfsdk:"sid"`
	Enabled types.Bool   `tfsdk:"enabled"`
	Action  types.String `tfsdk:"action"`

	Id types.String `tfsdk:"id"`
}

func ruleAdjustmentResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Intrusion detection rule adjustment (Services > Intrusion Detection > Policy > Rule adjustments): sets the enabled state " +
			"and action of one rule by its SID, ahead of any policy. OPNsense does not check that the SID exists, so an adjustment can be " +
			"created before any rules are downloaded, but it only takes effect while intrusion detection is enabled and a rule with this SID " +
			"is installed (from a downloaded ruleset or an `opnsense_ids_user_rule`). OPNsense advises policies over more than 100 adjustments. " +
			"Applying runs the IDS reconfigure, like the web UI's Apply button.",
		Attributes: map[string]schema.Attribute{
			"sid": schema.Int64Attribute{
				MarkdownDescription: "Signature ID (`sid`) of the rule to adjust.",
				Required:            true,
				Validators:          []validator.Int64{int64validator.Between(1, 4294967295)},
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable this rule (`false` disables it). Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"action": schema.StringAttribute{
				MarkdownDescription: "Rule configured action. One of `alert`, `drop`. Defaults to `\"alert\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("alert"),
				Validators:          []validator.String{stringvalidator.OneOf("alert", "drop")},
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the rule adjustment.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertRuleAdjustmentSchemaToStruct(d *ruleAdjustmentResourceModel) (*ids.PolicyRule, error) {
	return &ids.PolicyRule{
		SID:     tools.Int64ToString(d.SID.ValueInt64()),
		Enabled: tools.BoolToString(d.Enabled.ValueBool()),
		Action:  api.SelectedMap(d.Action.ValueString()),
	}, nil
}

func convertRuleAdjustmentStructToSchema(d *ids.PolicyRule) (*ruleAdjustmentResourceModel, error) {
	return &ruleAdjustmentResourceModel{
		SID:     types.Int64Value(tools.StringToInt64(d.SID)),
		Enabled: types.BoolValue(tools.StringToBool(d.Enabled)),
		Action:  types.StringValue(d.Action.String()),
	}, nil
}
