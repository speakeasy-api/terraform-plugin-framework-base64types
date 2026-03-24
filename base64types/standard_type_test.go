package base64types_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/speakeasy-api/terraform-plugin-framework-base64types/base64types"
)

func TestStandardTypeValueFromTerraform(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		in          tftypes.Value
		expectation attr.Value
		expectedErr string
	}{
		"valid base64": {
			in:          tftypes.NewValue(tftypes.String, "SGVsbG8gV29ybGQ="),
			expectation: base64types.NewStandardValue("SGVsbG8gV29ybGQ="),
		},
		"empty string": {
			in:          tftypes.NewValue(tftypes.String, ""),
			expectation: base64types.NewStandardValue(""),
		},
		"unknown": {
			in:          tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			expectation: base64types.NewStandardUnknown(),
		},
		"null": {
			in:          tftypes.NewValue(tftypes.String, nil),
			expectation: base64types.NewStandardNull(),
		},
		"wrong type": {
			in:          tftypes.NewValue(tftypes.Number, 123),
			expectedErr: "can't unmarshal tftypes.Number into *string, expected string",
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := base64types.StandardType{}.ValueFromTerraform(context.Background(), testCase.in)
			if err != nil {
				if testCase.expectedErr == "" {
					t.Fatalf("Unexpected error: %s", err)
				}

				if testCase.expectedErr != err.Error() {
					t.Fatalf("Expected error to be %q, got %q", testCase.expectedErr, err.Error())
				}

				return
			}

			if err == nil && testCase.expectedErr != "" {
				t.Fatalf("Expected error to be %q, didn't get an error", testCase.expectedErr)
			}

			if !got.Equal(testCase.expectation) {
				t.Errorf("Expected %+v, got %+v", testCase.expectation, got)
			}

			if testCase.expectation.IsNull() != testCase.in.IsNull() {
				t.Errorf("Expected null-ness match: expected %t, got %t", testCase.expectation.IsNull(), testCase.in.IsNull())
			}

			if testCase.expectation.IsUnknown() != !testCase.in.IsKnown() {
				t.Errorf("Expected unknown-ness match: expected %t, got %t", testCase.expectation.IsUnknown(), !testCase.in.IsKnown())
			}
		})
	}
}

func TestStandardTypeEqual(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		in       attr.Type
		expected bool
	}{
		"equal": {
			in:       base64types.StandardType{},
			expected: true,
		},
		"not equal - different custom type": {
			in:       base64types.URLType{},
			expected: false,
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := base64types.StandardType{}.Equal(testCase.in)

			if got != testCase.expected {
				t.Errorf("Expected %t, got %t", testCase.expected, got)
			}
		})
	}
}

func TestStandardTypeString(t *testing.T) {
	t.Parallel()

	got := base64types.StandardType{}.String()

	if got != "base64types.StandardType" {
		t.Errorf("Expected base64types.StandardType, got %s", got)
	}
}
