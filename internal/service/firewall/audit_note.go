package firewall

import (
	"fmt"

	"github.com/browningluke/opnsense-go/pkg/firewall"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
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

// resolveNote fills an unset note from the firewall after a write, for
// resources that store the plan instead of reading back.
func resolveNote(note *types.String, get func() (*firewall.Audit, error), diags *diag.Diagnostics) {
	if !note.IsUnknown() {
		return
	}
	a, err := get()
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Unable to read the rule note after write, got error: %s", err))
		return
	}
	*note = auditToNote(a)
}
