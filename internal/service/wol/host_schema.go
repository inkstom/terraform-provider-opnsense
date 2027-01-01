package wol

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/wol"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type hostResourceModel struct {
	Interface   types.String `tfsdk:"interface"`
	Mac         types.String `tfsdk:"mac"`
	Description types.String `tfsdk:"description"`

	Id types.String `tfsdk:"id"`
}

var macRegex = regexp.MustCompile(`^([0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2}$`)

func hostResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A host that Wake on LAN can wake (Services > Wake on LAN). Requires the `os-wol` plugin. " +
			"Sending the wake-up packet is an action, not configuration, so it is not part of this resource.",
		Attributes: map[string]schema.Attribute{
			"interface": schema.StringAttribute{
				MarkdownDescription: "Choose which interface this host is connected to. Takes an interface identifier such as `lan` or `opt1`.",
				Required:            true,
			},
			"mac": schema.StringAttribute{
				MarkdownDescription: "Enter a MAC address in the following format: `xx:xx:xx:xx:xx:xx`.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.RegexMatches(macRegex, "must be a MAC address in the format xx:xx:xx:xx:xx:xx")},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "You may enter a description here for your reference (not parsed). Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the host.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func convertHostSchemaToStruct(d *hostResourceModel) (*wol.Host, error) {
	return &wol.Host{
		Interface:   api.SelectedMap(d.Interface.ValueString()),
		Mac:         d.Mac.ValueString(),
		Description: d.Description.ValueString(),
	}, nil
}

func convertHostStructToSchema(d *wol.Host) (*hostResourceModel, error) {
	return &hostResourceModel{
		Interface:   types.StringValue(string(d.Interface)),
		Mac:         types.StringValue(d.Mac),
		Description: types.StringValue(d.Description),
	}, nil
}
