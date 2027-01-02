package proxy

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/proxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type pacRuleResourceModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	Description types.String `tfsdk:"description"`
	Matches     types.Set    `tfsdk:"matches"`
	JoinType    types.String `tfsdk:"join_type"`
	MatchType   types.String `tfsdk:"match_type"`
	Proxies     types.List   `tfsdk:"proxies"`

	Id types.String `tfsdk:"id"`
}

func pacRuleResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A PAC rule (Services > Web Proxy > Administration > Proxy Auto Config > Rules): if its matches hold, the client uses the listed proxies. Requires the `os-squid` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":     tools.OptBool("Please select if this rule should be added to the PAC file.", true),
			"description": optString("Enter a description for this rule. The description should help you to identify this rule."),
			"matches":     schema.SetAttribute{MarkdownDescription: "Select some matches you want to use in this rule, by UUID. These matches are joined using `join_type`.", ElementType: types.StringType, Required: true, Validators: []validator.Set{setvalidator.SizeAtLeast(1)}},
			"join_type":   schema.StringAttribute{MarkdownDescription: "Please select a separator to join the matches. Or means any match can be true, which can be used to configure the same proxy for multiple networks, while And means all matches must be true, which can be used to assign the proxy in a more detailed way. One of `and`, `or`.", Required: true, Validators: []validator.String{stringvalidator.OneOf("and", "or")}},
			"match_type":  schema.StringAttribute{MarkdownDescription: "Choose `if` to use the proxies when the matches evaluate as is, or `unless` to use the negated version: unless is used if you want to use the proxy for every host but not for some special ones. One of `if`, `unless`.", Required: true, Validators: []validator.String{stringvalidator.OneOf("if", "unless")}},
			"proxies":     schema.ListAttribute{MarkdownDescription: "Proxies to hand out, by UUID, in order of preference.", ElementType: types.StringType, Required: true, Validators: []validator.List{listvalidator.SizeAtLeast(1)}},
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the PAC rule.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertPacRuleSchemaToStruct(d *pacRuleResourceModel) (*proxy.PacRule, error) {
	return &proxy.PacRule{Rule: proxy.PacRuleItem{
		Enabled:     tools.BoolToString(d.Enabled.ValueBool()),
		Description: d.Description.ValueString(),
		Matches:     api.SelectedMapList(tools.SetToStringSlice(d.Matches)),
		JoinType:    api.SelectedMap(d.JoinType.ValueString()),
		MatchType:   api.SelectedMap(d.MatchType.ValueString()),
		Proxies:     api.SelectedMapListOrdered(tools.ListToStringSlice(d.Proxies)),
	}}, nil
}

func convertPacRuleStructToSchema(d *proxy.PacRule) (*pacRuleResourceModel, error) {
	return &pacRuleResourceModel{
		Enabled:     types.BoolValue(tools.StringToBool(d.Rule.Enabled)),
		Description: types.StringValue(d.Rule.Description),
		Matches:     tools.StringSliceToSet(d.Rule.Matches),
		JoinType:    types.StringValue(string(d.Rule.JoinType)),
		MatchType:   types.StringValue(string(d.Rule.MatchType)),
		Proxies:     tools.StringSliceToList(d.Rule.Proxies),
	}, nil
}
