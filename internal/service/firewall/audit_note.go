package firewall

import (
	"github.com/browningluke/opnsense-go/pkg/firewall"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The rule audit field (OPNsense 26.7.4 and later) is exposed as `note`, its
// only writable part. Unset keeps the firewall's value.

func noteResourceAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: "Add a note to describe why this rule was created or changed. OPNsense 26.7.4 and later; older versions read it back as `\"\"`. When unset, Terraform keeps the value configured in OPNsense; a new rule gets `\"\"`.",
		Optional:            true,
		Computed:            true,
		PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
}

func noteDataSourceAttribute() dschema.StringAttribute {
	return dschema.StringAttribute{
		MarkdownDescription: "Note describing why this rule was created or changed. Always `\"\"` before OPNsense 26.7.4.",
		Computed:            true,
	}
}

func noteToAudit(note types.String) *firewall.Audit {
	if note.IsNull() || note.IsUnknown() {
		return nil
	}
	return &firewall.Audit{UserData: firewall.AuditUserData{Note: note.ValueString()}}
}

func auditToNote(a *firewall.Audit) types.String {
	if a == nil {
		return types.StringValue("")
	}
	return types.StringValue(a.UserData.Note)
}
