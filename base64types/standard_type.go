package base64types

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var _ basetypes.StringTypable = (*StandardType)(nil)

// StandardType is an attribute type that represents a valid standard base64
// encoded string (RFC 4648, Section 4). This type uses the standard base64
// alphabet (+, /) with = padding and is the appropriate type for receiving
// Terraform filebase64() and base64encode() function output.
//
// Semantic equality logic is defined for StandardType such that two base64
// strings that decode to the same bytes are considered equal, preventing
// Terraform data consistency errors due to inconsequential encoding
// differences (e.g. trailing whitespace or padding variations).
type StandardType struct {
	basetypes.StringType
}

// String returns a human readable string of the type name.
func (t StandardType) String() string {
	return "base64types.StandardType"
}

// ValueType returns the Value type.
func (t StandardType) ValueType(_ context.Context) attr.Value {
	return Standard{}
}

// Equal returns true if the given type is equivalent.
func (t StandardType) Equal(o attr.Type) bool {
	other, ok := o.(StandardType)

	if !ok {
		return false
	}

	return t.StringType.Equal(other.StringType)
}

// ValueFromString returns a StringValuable type given a StringValue.
func (t StandardType) ValueFromString(_ context.Context, in basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return Standard{
		StringValue: in,
	}, nil
}

// ValueFromTerraform returns a Value given a tftypes.Value. This is meant to
// convert the tftypes.Value into a more convenient Go type for the provider to
// consume the data with.
func (t StandardType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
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
