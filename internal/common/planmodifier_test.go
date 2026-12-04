package common_test

import (
	"context"
	"strings"
	"testing"

	"github.com/auth0/terraform-provider-teams/internal/common"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestImmutableString(t *testing.T) {
	tests := map[string]struct {
		state     types.String
		plan      types.String
		wantError bool
	}{
		"null state allows any value": {
			state:     types.StringNull(),
			plan:      types.StringValue("admin@example.com"),
			wantError: false,
		},
		"null state with null plan": {
			state:     types.StringNull(),
			plan:      types.StringNull(),
			wantError: false,
		},
		"unchanged value is allowed": {
			state:     types.StringValue("public"),
			plan:      types.StringValue("public"),
			wantError: false,
		},
		"unknown plan is skipped": {
			state:     types.StringValue("public"),
			plan:      types.StringUnknown(),
			wantError: false,
		},
		"changed value is rejected": {
			state:     types.StringValue("public"),
			plan:      types.StringValue("private"),
			wantError: true,
		},
		"change from value to null is rejected": {
			state:     types.StringValue("us"),
			plan:      types.StringNull(),
			wantError: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m := common.ImmutableString("cloud")

			req := planmodifier.StringRequest{
				Path:       path.Root("cloud"),
				StateValue: tc.state,
				PlanValue:  tc.plan,
			}
			resp := &planmodifier.StringResponse{PlanValue: tc.plan}

			m.PlanModifyString(context.Background(), req, resp)

			if got := resp.Diagnostics.HasError(); got != tc.wantError {
				t.Fatalf("HasError() = %v, want %v (diags: %v)", got, tc.wantError, resp.Diagnostics)
			}
			if !tc.wantError {
				return
			}

			d := resp.Diagnostics.Errors()[0]
			if d.Summary() != "Attribute Is Immutable" {
				t.Errorf("summary = %q, want %q", d.Summary(), "Attribute Is Immutable")
			}
			for _, want := range []string{
				"create and delete only",
				"terraform apply -refresh-only",
				"lifecycle { ignore_changes = [cloud] }",
				"terraform apply -replace=",
			} {
				if !strings.Contains(d.Detail(), want) {
					t.Errorf("detail missing %q: %s", want, d.Detail())
				}
			}
		})
	}
}
