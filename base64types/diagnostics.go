package base64types

import "errors"

// decodeErrors joins one or two non-nil errors into a single string for
// diagnostic messages.
func decodeErrors(err1, err2 error) string {
	return errors.Join(err1, err2).Error()
}
