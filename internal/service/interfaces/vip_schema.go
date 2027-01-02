package interfaces

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/browningluke/terraform-provider-opnsense/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// vipResourceModel describes the resource data model.
type vipResourceModel struct {
	Mode        types.String `tfsdk:"mode"`
	Interface   types.String `tfsdk:"interface"`
	Network     types.String `tfsdk:"network"`
	Gateway     types.String `tfsdk:"gateway"`
	NoBind      types.Bool   `tfsdk:"no_bind"`
	NoExpand    types.Bool   `tfsdk:"no_expand"`
	NoSync      types.Bool   `tfsdk:"no_sync"`
	Description types.String `tfsdk:"description"`
	Password    types.String `tfsdk:"password"`
	Vhid        types.Int64  `tfsdk:"vhid"`
	Advbase     types.Int64  `tfsdk:"advbase"`
	Advskew     types.Int64  `tfsdk:"advskew"`
	Peer        types.String `tfsdk:"peer"`
	Peer6       types.String `tfsdk:"peer6"`
	Id          types.String `tfsdk:"id"`
}

func vipResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Virtual IPs allow an OPNsense firewall to assign multiple IP addresses to the same network interface.",

		Attributes: map[string]schema.Attribute{
			"mode": schema.StringAttribute{
				MarkdownDescription: "Mode of the VIP. One of `ipalias`, `carp` or `proxyarp`. `proxyarp` cannot be bound to by anything running on the firewall, such as IPsec, OpenVPN, etc. In most cases an `ipalias` should be used. `carp` requires `password` and `vhid`. Defaults to `ipalias`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("ipalias"),
				Validators: []validator.String{
					stringvalidator.OneOf("ipalias", "carp", "proxyarp"),
				},
			},
			"interface": schema.StringAttribute{
				MarkdownDescription: "Identifier of the interface this VIP applies to, e.g. `wan`, `lan`, `opt1`. Not the interface description shown in the UI. For an assigned interface, reference `opnsense_interfaces_assignment.<name>.id`. Defaults to `wan`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("wan"),
			},
			"network": schema.StringAttribute{
				MarkdownDescription: "Provide an address and subnet to use. (e.g 192.168.0.1/24)",
				Required:            true,
				Validators: []validator.String{
					validators.CIDR(),
				},
			},
			"gateway": schema.StringAttribute{
				MarkdownDescription: "For some interface types a gateway is required to configure an IP Alias (ppp/pppoe/tun), leave this field empty for all other interface types.",
				Optional:            true,
				Validators: []validator.String{
					validators.IpOrCIDR(),
				},
			},
			"no_bind": schema.BoolAttribute{
				MarkdownDescription: "Deny service binding. When enabled, services on the firewall that listen on all addresses of an interface (such as the web GUI, Unbound or NTP) won't bind to this VIP. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"no_expand": schema.BoolAttribute{
				MarkdownDescription: "Disable expansion of this entry into IPs on NAT lists (e.g. 192.168.1.0/24 expands to 256 entries). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"no_sync": schema.BoolAttribute{
				MarkdownDescription: "Exclude this item from HA synchronization. Enable manually for the same item on both master and backup to prevent changes, deletions, or syncing. If this setting is removed from the backup but kept on the master, the item will be deleted on the backup during synchronization. Useful for Unicast CARP: after initial sync, enable this and adjust Unicast IPs. Additional IP aliases in the same VHID group can then sync without overwriting their parent CARP VIP. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Optional:            true,
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "CARP only. The VHID group password, shared by every member of the group. Required when `mode` is `carp`.",
				Optional:            true,
				Sensitive:           true,
			},
			"vhid": schema.Int64Attribute{
				MarkdownDescription: "The VHID group that the machines will share, `1` to `255`. Required when `mode` is `carp`. An `ipalias` with a VHID joins that CARP group as an extra address.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 255),
				},
			},
			"advbase": schema.Int64Attribute{
				MarkdownDescription: "CARP only. The base of the advertisement interval in seconds, `1` to `254`. Defaults to `1`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(1),
				Validators: []validator.Int64{
					int64validator.Between(1, 254),
				},
			},
			"advskew": schema.Int64Attribute{
				MarkdownDescription: "CARP only. The skew added to the base advertisement interval to make one host advertise slower than another, in 1/256 of a second, `0` to `254`. Defaults to `0`.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
				Validators: []validator.Int64{
					int64validator.Between(0, 254),
				},
			},
			"peer": schema.StringAttribute{
				MarkdownDescription: "CARP only. Destination address to use when announcing, defaults to multicast, but can be configured as unicast address when multicast can not be used (for example with cloud providers). IPv4 VIPs only. Defaults to the multicast address `224.0.0.18`.",
				Optional:            true,
			},
			"peer6": schema.StringAttribute{
				MarkdownDescription: "CARP only. Destination address to use when announcing, defaults to multicast, but can be configured as unicast address when multicast can not be used (for example with cloud providers). IPv6 VIPs only. Defaults to the multicast address `ff02::12`.",
				Optional:            true,
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the VIP.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func vipDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "Virtual IPs allow an OPNsense firewall to assign multiple IP addresses to the same network interface.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the resource.",
				Required:            true,
			},
			"mode": schema.StringAttribute{
				MarkdownDescription: "Mode of the VIP. One of `ipalias`, `carp`, or `proxyarp`. `proxyarp` cannot be bound to by anything running on the firewall, such as IPsec, OpenVPN, etc. In most cases an `ipalias` should be used.",
				Computed:            true,
			},
			"interface": schema.StringAttribute{
				MarkdownDescription: "Identifier of the interface this VIP applies to, e.g. `wan`, `lan`, `opt1`.",
				Computed:            true,
			},
			"network": schema.StringAttribute{
				MarkdownDescription: "Provide an address and subnet to use. (e.g 192.168.0.1/24)",
				Computed:            true,
			},
			"gateway": schema.StringAttribute{
				MarkdownDescription: "For some interface types a gateway is required to configure an IP Alias (ppp/pppoe/tun), leave this field empty for all other interface types.",
				Computed:            true,
			},
			"no_bind": dschema.BoolAttribute{
				MarkdownDescription: "Deny service binding. When enabled, services on the firewall that listen on all addresses of an interface (such as the web GUI, Unbound or NTP) won't bind to this VIP.",
				Computed:            true,
			},
			"no_expand": dschema.BoolAttribute{
				MarkdownDescription: "Disable expansion of this entry into IPs on NAT lists.",
				Computed:            true,
			},
			"no_sync": dschema.BoolAttribute{
				MarkdownDescription: "Exclude this item from HA synchronization.",
				Computed:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description here for your reference (not parsed).",
				Computed:            true,
			},
			"password": dschema.StringAttribute{
				MarkdownDescription: "CARP only. The VHID group password.",
				Computed:            true,
				Sensitive:           true,
			},
			"vhid": dschema.Int64Attribute{
				MarkdownDescription: "The VHID group that the machines share.",
				Computed:            true,
			},
			"advbase": dschema.Int64Attribute{
				MarkdownDescription: "CARP only. The base of the advertisement interval in seconds.",
				Computed:            true,
			},
			"advskew": dschema.Int64Attribute{
				MarkdownDescription: "CARP only. The skew added to the base advertisement interval, in 1/256 of a second.",
				Computed:            true,
			},
			"peer": dschema.StringAttribute{
				MarkdownDescription: "CARP only. Unicast IPv4 address announcements are sent to. Empty means multicast.",
				Computed:            true,
			},
			"peer6": dschema.StringAttribute{
				MarkdownDescription: "CARP only. Unicast IPv6 address announcements are sent to. Empty means multicast.",
				Computed:            true,
			},
		},
	}
}

func convertVipSchemaToStruct(d *vipResourceModel) (*interfaces.Vip, error) {
	vhid := ""
	if !d.Vhid.IsNull() {
		vhid = tools.Int64ToString(d.Vhid.ValueInt64())
	}
	return &interfaces.Vip{
		Description: d.Description.ValueString(),
		Mode:        api.SelectedMap(d.Mode.ValueString()),
		Interface:   api.SelectedMap(d.Interface.ValueString()),
		Network:     d.Network.ValueString(),
		Gateway:     d.Gateway.ValueString(),
		NoBind:      tools.BoolToString(d.NoBind.ValueBool()),
		NoExpand:    tools.BoolToString(d.NoExpand.ValueBool()),
		NoSync:      tools.BoolToString(d.NoSync.ValueBool()),
		Password:    d.Password.ValueString(),
		Vhid:        vhid,
		Advbase:     tools.Int64ToString(d.Advbase.ValueInt64()),
		Advskew:     tools.Int64ToString(d.Advskew.ValueInt64()),
		// Always sent: a null peer means the multicast default, so it clears.
		Peer:  new(d.Peer.ValueString()),
		Peer6: new(d.Peer6.ValueString()),
	}, nil
}

func convertVipStructToSchema(d *interfaces.Vip) (*vipResourceModel, error) {
	return &vipResourceModel{
		Mode:        types.StringValue(d.Mode.String()),
		Interface:   types.StringValue(d.Interface.String()),
		Network:     types.StringValue(d.Network),
		Gateway:     tools.StringOrNull(d.Gateway),
		NoBind:      types.BoolValue(tools.StringToBool(d.NoBind)),
		NoExpand:    types.BoolValue(tools.StringToBool(d.NoExpand)),
		NoSync:      types.BoolValue(tools.StringToBool(d.NoSync)),
		Description: tools.StringOrNull(d.Description),
		Password:    tools.StringOrNull(d.Password),
		Vhid:        tools.StringToInt64Null(d.Vhid),
		Advbase:     tools.StringToInt64Null(d.Advbase),
		Advskew:     tools.StringToInt64Null(d.Advskew),
		Peer:        tools.StringOrNull(deref(d.Peer)),
		Peer6:       tools.StringOrNull(deref(d.Peer6)),
	}, nil
}
