package common

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ImmutableString returns a plan modifier that rejects changes to a string
// attribute at plan time instead of forcing the resource to be destroyed and
// recreated. Use it for attributes backed by a create/delete-only API, where
// an in-place change cannot be applied and an implicit destroy would be
// surprising and destructive.
//
// A null prior state is allowed through, so a value can settle on the first
// apply (including the first apply after a plain ID import, where the API may
// not return the attribute). Unknown plan values are skipped so they can be
// resolved by other modifiers such as UseStateForUnknown.
func ImmutableString(attribute string) planmodifier.String {
	return immutableStringModifier{attribute: attribute}
}

type immutableStringModifier struct {
	attribute string
}

func (m immutableStringModifier) Description(ctx context.Context) string {
	return fmt.Sprintf("%s is immutable; changing it after creation is not allowed.", m.attribute)
}

func (m immutableStringModifier) MarkdownDescription(ctx context.Context) string {
	return fmt.Sprintf("`%s` is immutable; changing it after creation is not allowed.", m.attribute)
}

func (m immutableStringModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.StateValue.IsNull() {
		return
	}
	if req.PlanValue.IsUnknown() {
		return
	}
	if req.StateValue.Equal(req.PlanValue) {
		return
	}
	resp.Diagnostics.AddAttributeError(
		req.Path,
		"Attribute Is Immutable",
		fmt.Sprintf(
			"The attribute %[1]s cannot be changed after creation because the Teams API supports create and "+
				"delete only. The value in state is %[2]q and the configuration asks for %[3]s. Choose one of "+
				"these ways forward.\n\n"+
				"1. If someone changed %[1]s in the Auth0 dashboard, run `terraform apply -refresh-only` to accept "+
				"the new value into state, then update the configuration to match.\n"+
				"2. If the value is managed outside Terraform, add `lifecycle { ignore_changes = [%[1]s] }` to the "+
				"resource.\n"+
				"3. To really change it, destroy and recreate the resource with `terraform apply -replace=<address>`, "+
				"where <address> is the resource address such as teams_tenant.example.",
			m.attribute, req.StateValue.ValueString(), planDescription(req.PlanValue),
		),
	)
}

// planDescription renders the planned value for the error message.
func planDescription(v types.String) string {
	if v.IsNull() {
		return "no value"
	}
	return fmt.Sprintf("%q", v.ValueString())
}
