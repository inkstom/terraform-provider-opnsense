package proxy

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

func optInt(desc string, v ...validator.Int64) schema.Int64Attribute {
	return schema.Int64Attribute{MarkdownDescription: desc + " Defaults to `-1`.",
		Optional: true, Computed: true, Default: int64default.StaticInt64(-1), Validators: v}
}

func optString(desc string, v ...validator.String) schema.StringAttribute {
	return optStringDefault(desc, "", v...)
}

func optStringDefault(desc, def string, v ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: desc + " Defaults to `\"" + def + "\"`.",
		Optional: true, Computed: true, Default: stringdefault.StaticString(def), Validators: v}
}
