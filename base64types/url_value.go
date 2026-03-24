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
	_ basetypes.StringValuable                   = (*URL)(nil)
	_ basetypes.StringValuableWithSemanticEquals = (*URL)(nil)
	_ xattr.ValidateableAttribute                = (*URL)(nil)
	_ function.ValidateableParameter             = (*URL)(nil)
)

// URL represents a valid URL and filename safe base64 encoded string
// (RFC 4648, Section 5). This type uses the base64url alphabet (-, _) with =
// padding.
//
// Semantic equality logic is defined for URL such that two base64url strings
// that decode to the same bytes are considered equal, preventing Terraform data
// consistency errors due to inconsequential encoding differences.
type URL struct {
	basetypes.StringValue
}

// Type returns a URLType.
func (v URL) Type(_ context.Context) attr.Type {
	return URLType{}
}

// Equal returns true if the given value is equivalent.
func (v URL) Equal(o attr.Value) bool {
	other, ok := o.(URL)

	if !ok {
		return false
	}

	return v.StringValue.Equal(other.StringValue)
}

// StringSemanticEquals returns true if the given base64url string value decodes
// to the same bytes as the current value. This prevents Terraform data
// consistency errors and resource drift due to inconsequential encoding
// differences.
func (v URL) StringSemanticEquals(_ context.Context, newValuable basetypes.StringValuable) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics

	newValue, ok := newValuable.(URL)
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

	oldBytes, err1 := base64.URLEncoding.DecodeString(v.ValueString())
	newBytes, err2 := base64.URLEncoding.DecodeString(newValue.ValueString())

	if err1 != nil || err2 != nil {
		diags.AddError(
			"Semantic Equality Check Error",
			"An unexpected error occurred while performing semantic equality checks. "+
				"Please report this to the provider developers.\n\n"+
				"Error: unable to decode base64url value(s) for comparison: "+decodeErrors(err1, err2),
		)

		return false, diags
	}

	return bytes.Equal(oldBytes, newBytes), diags
}

// ValidateAttribute implements attribute value validation. This type requires
// the value provided to be a String value that is valid base64url encoding
// (RFC 4648, Section 5).
func (v URL) ValidateAttribute(_ context.Context, req xattr.ValidateAttributeRequest, resp *xattr.ValidateAttributeResponse) {
	if v.IsUnknown() || v.IsNull() {
		return
	}

	if _, err := base64.URLEncoding.DecodeString(v.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid Base64 URL Value",
			"A string value was provided that is not valid base64url encoding (RFC 4648, Section 5).\n\n"+
				"Given Value: "+v.ValueString()+"\n"+
				"Error: "+err.Error()+"\n",
		)

		return
	}
}

// ValidateParameter implements provider-defined function parameter value
// validation. This type requires the value provided to be a String value that
// is valid base64url encoding (RFC 4648, Section 5).
func (v URL) ValidateParameter(_ context.Context, req function.ValidateParameterRequest, resp *function.ValidateParameterResponse) {
	if v.IsUnknown() || v.IsNull() {
		return
	}

	if _, err := base64.URLEncoding.DecodeString(v.ValueString()); err != nil {
		resp.Error = function.NewArgumentFuncError(
			req.Position,
			"Invalid Base64 URL Value: "+
				"A string value was provided that is not valid base64url encoding (RFC 4648, Section 5).\n\n"+
				"Given Value: "+v.ValueString()+"\n"+
				"Error: "+err.Error()+"\n",
		)

		return
	}
}

// ValueBytes decodes the base64url string to raw bytes. A null or unknown
// value returns nil bytes and no diagnostics.
func (v URL) ValueBytes() ([]byte, diag.Diagnostics) {
	var diags diag.Diagnostics

	if v.IsNull() || v.IsUnknown() {
		return nil, diags
	}

	decoded, err := base64.URLEncoding.DecodeString(v.ValueString())
	if err != nil {
		diags.AddError(
			"Base64 URL Decode Error",
			fmt.Sprintf("Unable to decode base64url value: %s", err),
		)

		return nil, diags
	}

	return decoded, diags
}

// ValueBytesPointer returns a pointer to decoded bytes, or nil if null or
// unknown.
func (v URL) ValueBytesPointer() (*[]byte, diag.Diagnostics) {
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

// NewURLNull creates a URL with a null value. Determine whether the value is
// null via the IsNull method.
func NewURLNull() URL {
	return URL{
		StringValue: basetypes.NewStringNull(),
	}
}

// NewURLUnknown creates a URL with an unknown value. Determine whether the
// value is unknown via the IsUnknown method.
func NewURLUnknown() URL {
	return URL{
		StringValue: basetypes.NewStringUnknown(),
	}
}

// NewURLValue creates a URL with a known base64url encoded string value.
// Access the value via the ValueString method.
func NewURLValue(value string) URL {
	return URL{
		StringValue: basetypes.NewStringValue(value),
	}
}

// NewURLPointerValue creates a URL with a null value if nil or a known value.
// Access the value via the ValueStringPointer method.
func NewURLPointerValue(value *string) URL {
	return URL{
		StringValue: basetypes.NewStringPointerValue(value),
	}
}

// NewURLValueFromBytes creates a URL by encoding raw bytes to base64url
// (RFC 4648, Section 5). A nil slice returns a null value.
func NewURLValueFromBytes(data []byte) URL {
	if data == nil {
		return NewURLNull()
	}

	return URL{
		StringValue: basetypes.NewStringValue(base64.URLEncoding.EncodeToString(data)),
	}
}
