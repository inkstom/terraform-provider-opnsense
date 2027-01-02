package dnscryptproxy

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/dnscryptproxy"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const dnsblID = "dnscrypt_proxy_dnsbl"

type dnsblResourceModel struct {
	Enabled types.Bool `tfsdk:"enabled"`
	Lists   types.Set  `tfsdk:"lists"`

	Id types.String `tfsdk:"id"`
}

func dnsblResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "DNSCrypt-Proxy DNS blocklist settings (Services > DNSCrypt-Proxy > Configuration > DNSBL). Applying it downloads the selected lists, so it needs internet access. Requires the `os-dnscrypt-proxy` plugin. This is a singleton that always exists, so it must be imported before Terraform manages it (`id = \"dnscrypt_proxy_dnsbl\"`); destroying it only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"enabled": tools.KeepBool("This will enable the use of DNS Blocklists for ADs, Malware, or both."),
			"lists":   tools.KeepSet("Select which kind of DNSBL you want to use. `ob`, `os`, `on` and `ons` need os-dnscrypt-proxy 1.17 or later (OPNsense 26.7). One of `aa`, `ag`, `bla`, `blf`, `blp`, `el`, `ep`, `nc`, `pt`, `ob`, `os`, `on`, `ons`, `qf`, `sa`, `st`, `sb`, `ws`, `wsu`, `wse`, `yy`.", setvalidator.ValueStringsAre(stringvalidator.OneOf("aa", "ag", "bla", "blf", "blp", "el", "ep", "nc", "pt", "ob", "os", "on", "ons", "qf", "sa", "st", "sb", "ws", "wsu", "wse", "yy"))),
			"id":      schema.StringAttribute{Computed: true, MarkdownDescription: "Always `dnscrypt_proxy_dnsbl`.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func convertDnsblSchemaToStruct(d *dnsblResourceModel) (*dnscryptproxy.Dnsbl, error) {
	return &dnscryptproxy.Dnsbl{
		Enabled: tools.BoolToString(d.Enabled.ValueBool()),
		Type:    api.SelectedMapList(tools.SetToStringSlice(d.Lists)),
	}, nil
}

func convertDnsblStructToSchema(d *dnscryptproxy.Dnsbl) (*dnsblResourceModel, error) {
	return &dnsblResourceModel{
		Enabled: types.BoolValue(tools.StringToBool(d.Enabled)),
		Lists:   tools.StringSliceToSet(d.Type),
		Id:      types.StringValue(dnsblID),
	}, nil
}
