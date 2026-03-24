package base64types

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/attr/xattr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var (
	_ basetypes.StringValuable                   = (*Standard)(nil)
	_ basetypes.StringValuableWithSemanticEquals = (*Standard)(nil)
	_ xattr.ValidateableAttribute                = (*Standard)(nil)
	_ function.ValidateableParameter             = (*Standard)(nil)
)

// Standard represents a valid standard base64 encoded string (RFC 4648,
// Section 4). This type uses the standard base64 alphabet (+, /) with =
// padding and is the appropriate type for receiving Terraform filebase64() and
// base64encode() function output.
//
// Semantic equality logic is defined for Standard such that two base64 strings
// that decode to the same bytes are considered equal, preventing Terraform data
// consistency errors due to inconsequential encoding differences.
type Standard struct {
	basetypes.StringValue
}

// Type returns a StandardType.
func (v Standard) Type(_ context.Context) attr.Type {
	return StandardType{}
}

// Equal returns true if the given value is equivalent.
func (v Standard) Equal(o attr.Value) bool {
	other, ok := o.(Standard)

	if !ok {
		return false
	}

	return v.StringValue.Equal(other.StringValue)
}

// StringSemanticEquals returns true if the given base64 string value decodes to
// the same bytes as the current value. This prevents Terraform data consistency
// errors and resource drift due to inconsequential encoding differences.
func (v Standard) StringSemanticEquals(_ context.Context, newValuable basetypes.StringValuable) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics

	newValue, ok := newValuable.(Standard)
	if !ok {
		diags.AddError(
			"Semantic Equality Check Error",
			"An unexpected value type was received while performing semantic equality checks. "+
				"Please report this to the provider developers.\n\n"+
				"Expected Value Type: "+fmt.Sprintf("%T", v)+"\n"+
				"Got Value Type: "+fmt.Sprintf("%T", newValuable),
		)

		return false, diags
	}

	oldBytes, err1 := base64.StdEncoding.DecodeString(v.ValueString())
	newBytes, err2 := base64.StdEncoding.DecodeString(newValue.ValueString())

	if err1 != nil || err2 != nil {
		diags.AddError(
			"Semantic Equality Check Error",
			"An unexpected error occurred while performing semantic equality checks. "+
				"Please report this to the provider developers.\n\n"+
				"Error: unable to decode base64 value(s) for comparison: "+decodeErrors(err1, err2),
		)

		return false, diags
	}

	return bytes.Equal(oldBytes, newBytes), diags
}

// ValidateAttribute implements attribute value validation. This type requires
// the value provided to be a String value that is valid standard base64
// (RFC 4648, Section 4).
func (v Standard) ValidateAttribute(_ context.Context, req xattr.ValidateAttributeRequest, resp *xattr.ValidateAttributeResponse) {
	if v.IsUnknown() || v.IsNull() {
		return
	}

	if _, err := base64.StdEncoding.DecodeString(v.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid Base64 Standard Value",
			"A string value was provided that is not valid standard base64 encoding (RFC 4648, Section 4). "+
				"Use the filebase64() function to encode binary files or base64encode() to encode strings.\n\n"+
				"Given Value: "+v.ValueString()+"\n"+
				"Error: "+err.Error()+"\n",
		)

		return
	}
}

// ValidateParameter implements provider-defined function parameter value
// validation. This type requires the value provided to be a String value that
// is valid standard base64 (RFC 4648, Section 4).
func (v Standard) ValidateParameter(_ context.Context, req function.ValidateParameterRequest, resp *function.ValidateParameterResponse) {
	if v.IsUnknown() || v.IsNull() {
		return
	}

	if _, err := base64.StdEncoding.DecodeString(v.ValueString()); err != nil {
		resp.Error = function.NewArgumentFuncError(
			req.Position,
			"Invalid Base64 Standard Value: "+
				"A string value was provided that is not valid standard base64 encoding (RFC 4648, Section 4). "+
				"Use the filebase64() function to encode binary files or base64encode() to encode strings.\n\n"+
				"Given Value: "+v.ValueString()+"\n"+
				"Error: "+err.Error()+"\n",
		)

		return
	}
}

// ValueBytes decodes the base64 string to raw bytes. A null or unknown value
// returns nil bytes and no diagnostics.
func (v Standard) ValueBytes() ([]byte, diag.Diagnostics) {
	var diags diag.Diagnostics

	if v.IsNull() || v.IsUnknown() {
		return nil, diags
	}

	decoded, err := base64.StdEncoding.DecodeString(v.ValueString())
	if err != nil {
		diags.AddError(
			"Base64 Standard Decode Error",
			fmt.Sprintf("Unable to decode base64 value: %s", err),
		)

		return nil, diags
	}

	return decoded, diags
}

// ValueBytesPointer returns a pointer to decoded bytes, or nil if null or
// unknown.
func (v Standard) ValueBytesPointer() (*[]byte, diag.Diagnostics) {
	var diags diag.Diagnostics

	if v.IsNull() || v.IsUnknown() {
		return nil, diags
	}

	decoded, diags := v.ValueBytes()
	if diags.HasError() {
		return nil, diags
	}

	return &decoded, diags
}

// NewStandardNull creates a Standard with a null value. Determine whether the
// value is null via the IsNull method.
func NewStandardNull() Standard {
	return Standard{
		StringValue: basetypes.NewStringNull(),
	}
}

// NewStandardUnknown creates a Standard with an unknown value. Determine
// whether the value is unknown via the IsUnknown method.
func NewStandardUnknown() Standard {
	return Standard{
		StringValue: basetypes.NewStringUnknown(),
	}
}

// NewStandardValue creates a Standard with a known base64 encoded string
// value. Access the value via the ValueString method.
func NewStandardValue(value string) Standard {
	return Standard{
		StringValue: basetypes.NewStringValue(value),
	}
}

// NewStandardPointerValue creates a Standard with a null value if nil or a
// known value. Access the value via the ValueStringPointer method.
func NewStandardPointerValue(value *string) Standard {
	return Standard{
		StringValue: basetypes.NewStringPointerValue(value),
	}
}

// NewStandardValueFromBytes creates a Standard by encoding raw bytes to
// standard base64 (RFC 4648, Section 4). A nil slice returns a null value.
func NewStandardValueFromBytes(data []byte) Standard {
	if data == nil {
		return NewStandardNull()
	}

	return Standard{
		StringValue: basetypes.NewStringValue(base64.StdEncoding.EncodeToString(data)),
	}
}
