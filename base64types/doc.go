// Package base64types contains Terraform Plugin Framework Custom Type
// implementations for base64 encoded strings (RFC 4648).
//
// Standard (Section 4) uses the standard base64 alphabet (+, /) with padding
// and is the appropriate type for receiving Terraform filebase64() and
// base64encode() function output.
//
// URL (Section 5) uses the URL and filename safe base64 alphabet (-, _) with
// padding and is appropriate for values that must be safe for use in URLs and
// filenames.
package base64types
