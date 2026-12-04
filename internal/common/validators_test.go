package common

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func runStringValidator(v validator.String, value string) bool {
	req := validator.StringRequest{
		ConfigValue: types.StringValue(value),
	}
	resp := &validator.StringResponse{}
	v.ValidateString(context.Background(), req, resp)
	return !resp.Diagnostics.HasError()
}

func TestEmailValidator(t *testing.T) {
	v := EmailValidator()
	valid := []string{"user@example.com", "first.last+tag@sub.example.co"}
	invalid := []string{"not-an-email", "missing@tld", "@example.com", "user@"}

	for _, e := range valid {
		if !runStringValidator(v, e) {
			t.Errorf("expected %q to be valid", e)
		}
	}
	for _, e := range invalid {
		if runStringValidator(v, e) {
			t.Errorf("expected %q to be invalid", e)
		}
	}
}
