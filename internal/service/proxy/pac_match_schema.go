package proxy

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/proxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type pacMatchResourceModel struct {
	Name            types.String `tfsdk:"name"`
	Description     types.String `tfsdk:"description"`
	Negate          types.Bool   `tfsdk:"negate"`
	MatchType       types.String `tfsdk:"match_type"`
	Hostname        types.String `tfsdk:"hostname"`
	URL             types.String `tfsdk:"url"`
	Network         types.String `tfsdk:"network"`
	DomainLevelFrom types.Int64  `tfsdk:"domain_level_from"`
	DomainLevelTo   types.Int64  `tfsdk:"domain_level_to"`
	TimeFrom        types.Int64  `tfsdk:"time_from"`
	TimeTo          types.Int64  `tfsdk:"time_to"`
	DateFrom        types.String `tfsdk:"date_from"`
	DateTo          types.String `tfsdk:"date_to"`
	WeekdayFrom     types.String `tfsdk:"weekday_from"`
	WeekdayTo       types.String `tfsdk:"weekday_to"`

	Id types.String `tfsdk:"id"`
}

func pacMatchResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A PAC match (Services > Web Proxy > Administration > Proxy Auto Config > Matches). Which of the arguments are used depends on `match_type`. Requires the `os-squid` plugin.",
		Attributes: map[string]schema.Attribute{
			"name":              schema.StringAttribute{MarkdownDescription: "Select a name for this match.", Required: true},
			"description":       optString("Enter a description for this match."),
			"negate":            tools.OptBool("Negate this match. For example you can match if a host is not inside a network.", false),
			"match_type":        schema.StringAttribute{MarkdownDescription: "Select the type of the match. Depending on the match, you will need different arguments. One of `url_matches`, `hostname_matches`, `dns_domain_is`, `destination_in_net`, `my_ip_in_net`, `plain_hostname`, `is_resolvable`, `dns_domain_levels`, `weekday_range`, `date_range`, `time_range`.", Required: true, Validators: []validator.String{stringvalidator.OneOf("url_matches", "hostname_matches", "dns_domain_is", "destination_in_net", "my_ip_in_net", "plain_hostname", "is_resolvable", "dns_domain_levels", "weekday_range", "date_range", "time_range")}},
			"hostname":          optString("Enter a hostname pattern like `*.opnsense.org` (`hostname_matches`) or a domain (`dns_domain_is`, `is_resolvable`)."),
			"url":               optString("Enter a URL pattern like forum.opnsense.org/index*."),
			"network":           optString("Enter the network address to match in CIDR notation for example like 127.0.0.1/8 or ::1/128."),
			"domain_level_from": optInt("Enter the minimum amount of dots in the domain name. `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(0))),
			"domain_level_to":   optInt("Enter the maximum amount of dots in the domain name. `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(0))),
			"time_from":         optInt("Enter start hour (minimum 0). `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.AtLeast(0))),
			"time_to":           optInt("Enter the end time (maximum 23, minimum 0 or start time). `-1` leaves it empty.", int64validator.Any(int64validator.OneOf(-1), int64validator.Between(0, 23))),
			"date_from":         optStringDefault("Enter the first month. One of `JAN`, `FEB`, `MAR`, `APR`, `MAY`, `JUN`, `JUL`, `AUG`, `SEP`, `OCT`, `NOV`, `DEC`.", "JAN", stringvalidator.OneOf("JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC")),
			"date_to":           optStringDefault("Enter the last month (maximum December, minimum January or From Month). One of `JAN`, `FEB`, `MAR`, `APR`, `MAY`, `JUN`, `JUL`, `AUG`, `SEP`, `OCT`, `NOV`, `DEC`.", "DEC", stringvalidator.OneOf("JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC")),
			"weekday_from":      optStringDefault("Enter the first day of the week. One of `MON`, `TUE`, `WED`, `THU`, `FRI`, `SAT`, `SUN`.", "MON", stringvalidator.OneOf("MON", "TUE", "WED", "THU", "FRI", "SAT", "SUN")),
			"weekday_to":        optStringDefault("Enter the last day of the week. One of `MON`, `TUE`, `WED`, `THU`, `FRI`, `SAT`, `SUN`.", "SUN", stringvalidator.OneOf("MON", "TUE", "WED", "THU", "FRI", "SAT", "SUN")),
			"id":                schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the PAC match.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertPacMatchSchemaToStruct(d *pacMatchResourceModel) (*proxy.PacMatch, error) {
	return &proxy.PacMatch{Match: proxy.PacMatchItem{
		Name:            d.Name.ValueString(),
		Description:     d.Description.ValueString(),
		Negate:          tools.BoolToString(d.Negate.ValueBool()),
		MatchType:       api.SelectedMap(d.MatchType.ValueString()),
		Hostname:        d.Hostname.ValueString(),
		Url:             d.URL.ValueString(),
		Network:         d.Network.ValueString(),
		DomainLevelFrom: tools.Int64ToStringNegative(d.DomainLevelFrom.ValueInt64()),
		DomainLevelTo:   tools.Int64ToStringNegative(d.DomainLevelTo.ValueInt64()),
		TimeFrom:        tools.Int64ToStringNegative(d.TimeFrom.ValueInt64()),
		TimeTo:          tools.Int64ToStringNegative(d.TimeTo.ValueInt64()),
		DateFrom:        api.SelectedMap(d.DateFrom.ValueString()),
		DateTo:          api.SelectedMap(d.DateTo.ValueString()),
		WeekdayFrom:     api.SelectedMap(d.WeekdayFrom.ValueString()),
		WeekdayTo:       api.SelectedMap(d.WeekdayTo.ValueString()),
	}}, nil
}

func convertPacMatchStructToSchema(d *proxy.PacMatch) (*pacMatchResourceModel, error) {
	return &pacMatchResourceModel{
		Name:            types.StringValue(d.Match.Name),
		Description:     types.StringValue(d.Match.Description),
		Negate:          types.BoolValue(tools.StringToBool(d.Match.Negate)),
		MatchType:       types.StringValue(string(d.Match.MatchType)),
		Hostname:        types.StringValue(d.Match.Hostname),
		URL:             types.StringValue(d.Match.Url),
		Network:         types.StringValue(d.Match.Network),
		DomainLevelFrom: types.Int64Value(tools.StringToInt64(d.Match.DomainLevelFrom)),
		DomainLevelTo:   types.Int64Value(tools.StringToInt64(d.Match.DomainLevelTo)),
		TimeFrom:        types.Int64Value(tools.StringToInt64(d.Match.TimeFrom)),
		TimeTo:          types.Int64Value(tools.StringToInt64(d.Match.TimeTo)),
		DateFrom:        types.StringValue(string(d.Match.DateFrom)),
		DateTo:          types.StringValue(string(d.Match.DateTo)),
		WeekdayFrom:     types.StringValue(string(d.Match.WeekdayFrom)),
		WeekdayTo:       types.StringValue(string(d.Match.WeekdayTo)),
	}, nil
}
