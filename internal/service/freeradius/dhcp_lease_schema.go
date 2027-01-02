package freeradius

import (
	"regexp"

	"github.com/browningluke/opnsense-go/pkg/freeradius"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type dhcpLeaseResourceModel struct {
	Enabled    types.Bool   `tfsdk:"enabled"`
	MACAddress types.String `tfsdk:"mac_address"`
	IPAddress  types.String `tfsdk:"ip_address"`

	Id types.String `tfsdk:"id"`
}

func dhcpLeaseResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A static FreeRADIUS DHCP lease (Services > FreeRADIUS > DHCP Leases). Requires the `os-freeradius` plugin.",
		Attributes: map[string]schema.Attribute{
			"enabled":     tools.OptBool("This will enable or disable the static DHCP lease.", true),
			"mac_address": schema.StringAttribute{MarkdownDescription: "Set the MAC address for this static lease.", Required: true, Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^[0-9a-fA-F:]{17}$`), "must be a MAC address like 00:11:22:33:44:55")}},
			"ip_address":  schema.StringAttribute{MarkdownDescription: "Set the IP address for this static lease.", Required: true},
			"id":          schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the DHCP lease.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertDHCPLeaseSchemaToStruct(d *dhcpLeaseResourceModel) (*freeradius.Lease, error) {
	return &freeradius.Lease{
		Enabled: tools.BoolToString(d.Enabled.ValueBool()),
		MAC:     d.MACAddress.ValueString(),
		IP:      d.IPAddress.ValueString(),
	}, nil
}

func convertDHCPLeaseStructToSchema(d *freeradius.Lease) (*dhcpLeaseResourceModel, error) {
	return &dhcpLeaseResourceModel{
		Enabled:    types.BoolValue(tools.StringToBool(d.Enabled)),
		MACAddress: types.StringValue(d.MAC),
		IPAddress:  types.StringValue(d.IP),
	}, nil
}
