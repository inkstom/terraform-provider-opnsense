package freeradius

import (
	"strconv"

	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func optInt(desc string, def int64, v ...validator.Int64) schema.Int64Attribute {
	return schema.Int64Attribute{MarkdownDescription: desc + " Defaults to `" + strconv.FormatInt(def, 10) + "`.",
		Optional: true, Computed: true, Default: int64default.StaticInt64(def), Validators: v}
}

func optString(desc, def string, v ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: desc + " Defaults to `" + strconv.Quote(def) + "`.",
		Optional: true, Computed: true, Default: stringdefault.StaticString(def), Validators: v}
}

func optSet(desc string, v ...validator.Set) schema.SetAttribute {
	return schema.SetAttribute{MarkdownDescription: desc + " Defaults to `[]`.", ElementType: types.StringType,
		Optional: true, Computed: true, Default: setdefault.StaticValue(tools.EmptySetValue(types.StringType)), Validators: v}
}
