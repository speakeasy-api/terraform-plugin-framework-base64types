package base64types_test

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr/xattr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/speakeasy-api/terraform-plugin-framework-base64types/base64types"
)

func TestURLValidateAttribute(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		value         base64types.URL
		expectedDiags diag.Diagnostics
	}{
		"empty struct": {
			value: base64types.URL{},
		},
		"null": {
			value: base64types.NewURLNull(),
		},
		"unknown": {
			value: base64types.NewURLUnknown(),
		},
		"valid - simple string": {
			value: base64types.NewURLValue("SGVsbG8gV29ybGQ="),
		},
		"valid - empty string": {
			value: base64types.NewURLValue(""),
		},
		"valid - binary data": {
			value: base64types.NewURLValue(base64.URLEncoding.EncodeToString([]byte{0x00, 0xFF, 0x80})),
		},
		"valid - with hyphen and underscore": {
			// base64url containing - and _ characters
			value: base64types.NewURLValue("ab-c_d=="),
		},
		"invalid - not base64": {
			value: base64types.NewURLValue("not valid base64!!!"),
			expectedDiags: diag.Diagnostics{
				diag.NewAttributeErrorDiagnostic(
					path.Root("test"),
					"Invalid Base64 URL Value",
					"A string value was provided that is not valid base64url encoding (RFC 4648, Section 5).\n\n"+
						"Given Value: not valid base64!!!\n"+
						"Error: illegal base64 data at input byte 3\n",
				),
			},
		},
		"invalid - standard base64 alphabet": {
			// Contains + and / which are standard base64, not base64url
			value: base64types.NewURLValue("ab+c/d=="),
			expectedDiags: diag.Diagnostics{
				diag.NewAttributeErrorDiagnostic(
					path.Root("test"),
					"Invalid Base64 URL Value",
					"A string value was provided that is not valid base64url encoding (RFC 4648, Section 5).\n\n"+
						"Given Value: ab+c/d==\n"+
						"Error: illegal base64 data at input byte 2\n",
				),
			},
		},
		"invalid - missing padding": {
			value: base64types.NewURLValue("SGVsbG8gV29ybGQ"),
			expectedDiags: diag.Diagnostics{
				diag.NewAttributeErrorDiagnostic(
					path.Root("test"),
					"Invalid Base64 URL Value",
					"A string value was provided that is not valid base64url encoding (RFC 4648, Section 5).\n\n"+
						"Given Value: SGVsbG8gV29ybGQ\n"+
						"Error: illegal base64 data at input byte 12\n",
				),
			},
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resp := xattr.ValidateAttributeResponse{}

			testCase.value.ValidateAttribute(
				context.Background(),
				xattr.ValidateAttributeRequest{
					Path: path.Root("test"),
				},
				&resp,
			)

			if diff := cmp.Diff(resp.Diagnostics, testCase.expectedDiags); diff != "" {
				t.Errorf("Unexpected diagnostics (-got, +expected): %s", diff)
			}
		})
	}
}

func TestURLValidateParameter(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		value           base64types.URL
		expectedFuncErr *function.FuncError
	}{
		"empty struct": {
			value: base64types.URL{},
		},
		"null": {
			value: base64types.NewURLNull(),
		},
		"unknown": {
			value: base64types.NewURLUnknown(),
		},
		"valid - simple string": {
			value: base64types.NewURLValue("SGVsbG8gV29ybGQ="),
		},
		"valid - empty string": {
			value: base64types.NewURLValue(""),
		},
		"invalid - not base64url": {
			value: base64types.NewURLValue("not valid base64!!!"),
			expectedFuncErr: function.NewArgumentFuncError(
				0,
				"Invalid Base64 URL Value: "+
					"A string value was provided that is not valid base64url encoding (RFC 4648, Section 5).\n\n"+
					"Given Value: not valid base64!!!\n"+
					"Error: illegal base64 data at input byte 3\n",
			),
		},
		"invalid - missing padding": {
			value: base64types.NewURLValue("SGVsbG8gV29ybGQ"),
			expectedFuncErr: function.NewArgumentFuncError(
				0,
				"Invalid Base64 URL Value: "+
					"A string value was provided that is not valid base64url encoding (RFC 4648, Section 5).\n\n"+
					"Given Value: SGVsbG8gV29ybGQ\n"+
					"Error: illegal base64 data at input byte 12\n",
			),
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resp := function.ValidateParameterResponse{}

			testCase.value.ValidateParameter(
				context.Background(),
				function.ValidateParameterRequest{
					Position: 0,
				},
				&resp,
			)

			if diff := cmp.Diff(resp.Error, testCase.expectedFuncErr); diff != "" {
				t.Errorf("Unexpected function error (-got, +expected): %s", diff)
			}
		})
	}
}

func TestURLStringSemanticEquals(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		currentValue  base64types.URL
		givenValue    basetypes.StringValuable
		expectedMatch bool
		expectedDiags diag.Diagnostics
	}{
		"equal - identical strings": {
			currentValue:  base64types.NewURLValue("SGVsbG8gV29ybGQ="),
			givenValue:    base64types.NewURLValue("SGVsbG8gV29ybGQ="),
			expectedMatch: true,
		},
		"not equal - different content": {
			currentValue:  base64types.NewURLValue("SGVsbG8="),
			givenValue:    base64types.NewURLValue("V29ybGQ="),
			expectedMatch: false,
		},
		"error - decode error in current value": {
			currentValue:  base64types.NewURLValue("not-valid!!!"),
			givenValue:    base64types.NewURLValue("SGVsbG8="),
			expectedMatch: false,
			expectedDiags: diag.Diagnostics{
				diag.NewErrorDiagnostic(
					"Semantic Equality Check Error",
					"An unexpected error occurred while performing semantic equality checks. "+
						"Please report this to the provider developers.\n\n"+
						"Error: unable to decode base64url value(s) for comparison: illegal base64 data at input byte 9",
				),
			},
		},
		"error - decode error in new value": {
			currentValue:  base64types.NewURLValue("SGVsbG8="),
			givenValue:    base64types.NewURLValue("not-valid!!!"),
			expectedMatch: false,
			expectedDiags: diag.Diagnostics{
				diag.NewErrorDiagnostic(
					"Semantic Equality Check Error",
					"An unexpected error occurred while performing semantic equality checks. "+
						"Please report this to the provider developers.\n\n"+
						"Error: unable to decode base64url value(s) for comparison: illegal base64 data at input byte 9",
				),
			},
		},
		"error - wrong value type": {
			currentValue:  base64types.NewURLValue("SGVsbG8="),
			givenValue:    basetypes.NewStringValue("SGVsbG8="),
			expectedMatch: false,
			expectedDiags: diag.Diagnostics{
				diag.NewErrorDiagnostic(
					"Semantic Equality Check Error",
					"An unexpected value type was received while performing semantic equality checks. "+
						"Please report this to the provider developers.\n\n"+
						"Expected Value Type: base64types.URL\n"+
						"Got Value Type: basetypes.StringValue",
				),
			},
		},
		"error - wrong custom type": {
			currentValue:  base64types.NewURLValue("SGVsbG8="),
			givenValue:    base64types.NewStandardValue("SGVsbG8="),
			expectedMatch: false,
			expectedDiags: diag.Diagnostics{
				diag.NewErrorDiagnostic(
					"Semantic Equality Check Error",
					"An unexpected value type was received while performing semantic equality checks. "+
						"Please report this to the provider developers.\n\n"+
						"Expected Value Type: base64types.URL\n"+
						"Got Value Type: base64types.Standard",
				),
			},
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			match, diags := testCase.currentValue.StringSemanticEquals(context.Background(), testCase.givenValue)

			if testCase.expectedMatch != match {
				t.Errorf("Expected StringSemanticEquals to return: %t, but got: %t", testCase.expectedMatch, match)
			}

			if diff := cmp.Diff(diags, testCase.expectedDiags); diff != "" {
				t.Errorf("Unexpected diagnostics (-got, +expected): %s", diff)
			}
		})
	}
}

func TestURLValueBytes(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		value         base64types.URL
		expectedBytes []byte
		expectedDiags diag.Diagnostics
	}{
		"null": {
			value:         base64types.NewURLNull(),
			expectedBytes: nil,
		},
		"unknown": {
			value:         base64types.NewURLUnknown(),
			expectedBytes: nil,
		},
		"valid - Hello World": {
			value:         base64types.NewURLValue("SGVsbG8gV29ybGQ="),
			expectedBytes: []byte("Hello World"),
		},
		"valid - empty": {
			value:         base64types.NewURLValue(""),
			expectedBytes: []byte{},
		},
		"valid - binary data with url-safe chars": {
			value:         base64types.NewURLValue("AP-A"),
			expectedBytes: []byte{0x00, 0xFF, 0x80},
		},
		"invalid base64url": {
			value:         base64types.NewURLValue("not valid!!!"),
			expectedBytes: nil,
			expectedDiags: diag.Diagnostics{
				diag.NewErrorDiagnostic(
					"Base64 URL Decode Error",
					"Unable to decode base64url value: illegal base64 data at input byte 3",
				),
			},
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, diags := testCase.value.ValueBytes()

			if diff := cmp.Diff(got, testCase.expectedBytes); diff != "" {
				t.Errorf("Unexpected bytes (-got, +expected): %s", diff)
			}

			if diff := cmp.Diff(diags, testCase.expectedDiags); diff != "" {
				t.Errorf("Unexpected diagnostics (-got, +expected): %s", diff)
			}
		})
	}
}

func TestURLValueBytesPointer(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		value         base64types.URL
		expectedNil   bool
		expectedBytes []byte
		expectedDiags diag.Diagnostics
	}{
		"null": {
			value:       base64types.NewURLNull(),
			expectedNil: true,
		},
		"unknown": {
			value:       base64types.NewURLUnknown(),
			expectedNil: true,
		},
		"valid": {
			value:         base64types.NewURLValue("SGVsbG8="),
			expectedNil:   false,
			expectedBytes: []byte("Hello"),
		},
		"invalid base64url": {
			value:       base64types.NewURLValue("not valid!!!"),
			expectedNil: true,
			expectedDiags: diag.Diagnostics{
				diag.NewErrorDiagnostic(
					"Base64 URL Decode Error",
					"Unable to decode base64url value: illegal base64 data at input byte 3",
				),
			},
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, diags := testCase.value.ValueBytesPointer()

			if testCase.expectedNil && got != nil {
				t.Errorf("Expected nil, got %v", got)
			}

			if !testCase.expectedNil && got == nil {
				t.Fatal("Expected non-nil, got nil")
			}

			if !testCase.expectedNil && got != nil {
				if diff := cmp.Diff(*got, testCase.expectedBytes); diff != "" {
					t.Errorf("Unexpected bytes (-got, +expected): %s", diff)
				}
			}

			if diff := cmp.Diff(diags, testCase.expectedDiags); diff != "" {
				t.Errorf("Unexpected diagnostics (-got, +expected): %s", diff)
			}
		})
	}
}

func TestNewURLValue(t *testing.T) {
	t.Parallel()

	got := base64types.NewURLValue("SGVsbG8=")

	if got.IsNull() {
		t.Error("Expected non-null value")
	}

	if got.IsUnknown() {
		t.Error("Expected known value")
	}

	if got.ValueString() != "SGVsbG8=" {
		t.Errorf("Expected SGVsbG8=, got %s", got.ValueString())
	}
}

func TestNewURLPointerValue(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		value       *string
		expectNull  bool
		expectValue string
	}{
		"nil": {
			value:      nil,
			expectNull: true,
		},
		"non-nil": {
			value:       strPtr("SGVsbG8="),
			expectNull:  false,
			expectValue: "SGVsbG8=",
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := base64types.NewURLPointerValue(testCase.value)

			if got.IsNull() != testCase.expectNull {
				t.Errorf("Expected IsNull() to be %t, got %t", testCase.expectNull, got.IsNull())
			}

			if !testCase.expectNull && got.ValueString() != testCase.expectValue {
				t.Errorf("Expected %s, got %s", testCase.expectValue, got.ValueString())
			}
		})
	}
}

func TestNewURLValueFromBytes(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		data         []byte
		expectNull   bool
		expectString string
		expectBytes  []byte
	}{
		"nil": {
			data:       nil,
			expectNull: true,
		},
		"empty": {
			data:         []byte{},
			expectNull:   false,
			expectString: "",
			expectBytes:  []byte{},
		},
		"Hello World": {
			data:         []byte("Hello World"),
			expectNull:   false,
			expectString: "SGVsbG8gV29ybGQ=",
			expectBytes:  []byte("Hello World"),
		},
		"binary data": {
			data:         []byte{0x00, 0xFF, 0x80},
			expectNull:   false,
			expectString: "AP-A",
			expectBytes:  []byte{0x00, 0xFF, 0x80},
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := base64types.NewURLValueFromBytes(testCase.data)

			if got.IsNull() != testCase.expectNull {
				t.Errorf("Expected IsNull() to be %t, got %t", testCase.expectNull, got.IsNull())
			}

			if !testCase.expectNull {
				if got.ValueString() != testCase.expectString {
					t.Errorf("Expected ValueString() to be %q, got %q", testCase.expectString, got.ValueString())
				}

				decoded, diags := got.ValueBytes()
				if diags.HasError() {
					t.Fatalf("Unexpected error decoding: %v", diags)
				}

				if diff := cmp.Diff(decoded, testCase.expectBytes); diff != "" {
					t.Errorf("Round-trip bytes mismatch (-got, +expected): %s", diff)
				}
			}
		})
	}
}

func TestURLEqual(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		value    base64types.URL
		other    base64types.URL
		expected bool
	}{
		"equal - both null": {
			value:    base64types.NewURLNull(),
			other:    base64types.NewURLNull(),
			expected: true,
		},
		"equal - both unknown": {
			value:    base64types.NewURLUnknown(),
			other:    base64types.NewURLUnknown(),
			expected: true,
		},
		"equal - same value": {
			value:    base64types.NewURLValue("SGVsbG8="),
			other:    base64types.NewURLValue("SGVsbG8="),
			expected: true,
		},
		"not equal - different values": {
			value:    base64types.NewURLValue("SGVsbG8="),
			other:    base64types.NewURLValue("V29ybGQ="),
			expected: false,
		},
		"not equal - null vs value": {
			value:    base64types.NewURLNull(),
			other:    base64types.NewURLValue("SGVsbG8="),
			expected: false,
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := testCase.value.Equal(testCase.other)

			if got != testCase.expected {
				t.Errorf("Expected %t, got %t", testCase.expected, got)
			}
		})
	}
}
