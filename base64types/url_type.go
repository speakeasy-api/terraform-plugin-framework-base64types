package base64types

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var _ basetypes.StringTypable = (*URLType)(nil)

// URLType is an attribute type that represents a valid URL and filename safe
// base64 encoded string (RFC 4648, Section 5). This type uses the base64url
// alphabet (-, _) with = padding.
//
// Semantic equality logic is defined for URLType such that two base64url
// strings that decode to the same bytes are considered equal, preventing
// Terraform data consistency errors due to inconsequential encoding
// differences.
type URLType struct {
	basetypes.StringType
}

// String returns a human readable string of the type name.
func (t URLType) String() string {
	return "base64types.URLType"
}

// ValueType returns the Value type.
func (t URLType) ValueType(_ context.Context) attr.Value {
	return URL{}
}

// Equal returns true if the given type is equivalent.
func (t URLType) Equal(o attr.Type) bool {
	other, ok := o.(URLType)

	if !ok {
		return false
	}

	return t.StringType.Equal(other.StringType)
}

// ValueFromString returns a StringValuable type given a StringValue.
func (t URLType) ValueFromString(_ context.Context, in basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return URL{
		StringValue: in,
	}, nil
}

// ValueFromTerraform returns a Value given a tftypes.Value. This is meant to
// convert the tftypes.Value into a more convenient Go type for the provider to
// consume the data with.
func (t URLType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	attrValue, err := t.StringType.ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}

	stringValue, ok := attrValue.(basetypes.StringValue)
	if !ok {
		return nil, fmt.Errorf("unexpected value type of %T", attrValue)
	}

	stringValuable, diags := t.ValueFromString(ctx, stringValue)
	if diags.HasError() {
		return nil, fmt.Errorf("unexpected error converting StringValue to StringValuable: %v", diags)
	}

	return stringValuable, nil
}
