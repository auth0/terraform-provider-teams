package common

import (
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// EmailValidator validates that a string attribute is a well-formed email
// address. Used for tenant admin_email.
func EmailValidator() validator.String {
	return stringvalidator.RegexMatches(emailRegex, "must be a valid email address")
}
