package validators

import (
	"context"
	"net/netip"

	"github.com/hashicorp/terraform-plugin-framework-validators/helpers/validatordiag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// addrValidator accepts what parse accepts. Empty strings pass: attributes use "" to clear a value, and
// OPNsense validates required fields itself.
type addrValidator struct {
	description string
	parse       func(string) error
}

func (v addrValidator) Description(_ context.Context) string { return v.description }

func (v addrValidator) MarkdownDescription(ctx context.Context) string { return v.Description(ctx) }

func (v addrValidator) ValidateString(ctx context.Context, request validator.StringRequest, response *validator.StringResponse) {
	if request.ConfigValue.IsNull() || request.ConfigValue.IsUnknown() || request.ConfigValue.ValueString() == "" {
		return
	}
	if v.parse(request.ConfigValue.ValueString()) != nil {
		response.Diagnostics.Append(validatordiag.InvalidAttributeValueDiagnostic(
			request.Path, v.Description(ctx), request.ConfigValue.ValueString()))
	}
}

func parsePrefix(s string) error {
	_, err := netip.ParsePrefix(s)
	return err
}

// IpOrCIDR accepts an IPv4 or IPv6 address, with or without a prefix length.
func IpOrCIDR() validator.String {
	return addrValidator{
		description: "must be a valid IPv4 or IPv6 address or CIDR (e.g. 192.168.0.1, 192.168.0.0/24, 2001:db8::1, 2001:db8::/64)",
		parse: func(s string) error {
			if _, err := netip.ParseAddr(s); err == nil {
				return nil
			}
			return parsePrefix(s)
		},
	}
}

// CIDR accepts an IPv4 or IPv6 address with a prefix length. Host bits may be set (192.168.0.1/24), as
// OPNsense allows for interface and VIP addresses.
func CIDR() validator.String {
	return addrValidator{
		description: "must be a valid IPv4 or IPv6 CIDR (e.g. 192.168.0.0/24, 2001:db8::/64)",
		parse:       parsePrefix,
	}
}
