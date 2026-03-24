package base64types_test

import (
	"fmt"

	"github.com/speakeasy-api/terraform-plugin-framework-base64types/base64types"
)

type URLResourceModel struct {
	Token base64types.URL `tfsdk:"token"`
}

func ExampleURL_ValueBytes() {
	// For example purposes, typically the data model would be populated
	// automatically by Plugin Framework via Config, Plan or State.
	// https://developer.hashicorp.com/terraform/plugin/framework/handling-data/accessing-values
	data := URLResourceModel{
		Token: base64types.NewURLValue("SGVsbG8gV29ybGQ="),
	}

	// Check that the data is known and able to be decoded
	if !data.Token.IsNull() && !data.Token.IsUnknown() {
		decoded, diags := data.Token.ValueBytes()
		if diags.HasError() {
			return
		}

		// Output: Hello World
		fmt.Println(string(decoded))
	}
}

func ExampleNewURLValueFromBytes() {
	data := []byte("Hello World")
	v := base64types.NewURLValueFromBytes(data)

	// Output: SGVsbG8gV29ybGQ=
	fmt.Println(v.ValueString())
}
