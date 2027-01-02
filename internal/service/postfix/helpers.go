package postfix

import (
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

func optString(desc string, v ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: desc + " Defaults to `\"\"`.",
		Optional: true, Computed: true, Default: stringdefault.StaticString(""), Validators: v}
}

// oneAddress guards single-address map values: OPNsense stores them as a
// comma list, but Postfix BCC and canonical maps take one address.
var oneAddress = stringvalidator.RegexMatches(regexp.MustCompile(`^[^,]+$`), "must be a single address")
