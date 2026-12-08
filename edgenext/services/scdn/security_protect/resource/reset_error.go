package resource

import "strings"

// isIgnorableResetError reports whether a config reset failure during destroy
// can be safely ignored.
//
// WAF and DDoS configs are built-in properties of a security protection
// template, not standalone resources. The backend deletes them together with
// the template in one transaction, so by the time Terraform destroys the
// config resource the record may already be gone. A reset failure in that
// situation must not block the destroy flow.
func isIgnorableResetError(err error) bool {
	if err == nil {
		return false
	}

	msg := strings.ToLower(err.Error())
	ignorableKeywords := []string{
		"1011000", // database operation failed, returned when the record is already gone
		"database operation failed",
		"not found",
		"notfound",
		"does not exist",
		"404",
	}

	for _, keyword := range ignorableKeywords {
		if strings.Contains(msg, keyword) {
			return true
		}
	}
	return false
}
