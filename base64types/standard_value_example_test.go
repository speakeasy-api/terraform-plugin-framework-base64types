package base64types_test

import (
	"fmt"

	"github.com/speakeasy-api/terraform-plugin-framework-base64types/base64types"
)

type StandardResourceModel struct {
	FileContent base64types.Standard `tfsdk:"file_content"`
}

func ExampleStandard_ValueBytes() {
	// For example purposes, typically the data model would be populated
	// automatically by Plugin Framework via Config, Plan or State.
	// https://developer.hashicorp.com/terraform/plugin/framework/handling-data/accessing-values
	data := StandardResourceModel{
		FileContent: base64types.NewStandardValue("SGVsbG8gV29ybGQ="),
	}

	// Check that the data is known and able to be decoded
	if !data.FileContent.IsNull() && !data.FileContent.IsUnknown() {
		decoded, diags := data.FileContent.ValueBytes()
		if diags.HasError() {
			return
		}

		// Output: Hello World
		fmt.Println(string(decoded))
	}
}

func ExampleNewStandardValueFromBytes() {
	data := []byte("Hello World")
	v := base64types.NewStandardValueFromBytes(data)

	// Output: SGVsbG8gV29ybGQ=
	fmt.Println(v.ValueString())
}
