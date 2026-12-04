package tenant

import (
	"errors"
	"testing"

	teams "github.com/auth0/teams-go"
	"github.com/auth0/teams-go/core"
)

func TestIsDeleteLimitError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"code in type", &teams.TooManyRequestsError{APIError: core.NewAPIError(429, nil, errors.New(`{"status":429,"type":"DAILY_DELETE_TENANT_LIMIT_REACHED","title":"Limit reached"}`))}, true},
		{"code in details", &teams.TooManyRequestsError{APIError: core.NewAPIError(429, nil, errors.New(`{"details":"DAILY_DELETE_TENANT_LIMIT_REACHED"}`))}, true},
		{"code with a non 429 status", &teams.ForbiddenError{APIError: core.NewAPIError(403, nil, errors.New(`{"type":"DAILY_DELETE_TENANT_LIMIT_REACHED"}`))}, true},
		{"plain text containing the code", errors.New("request failed: DAILY_DELETE_TENANT_LIMIT_REACHED"), true},
		{"plain rate limit", &teams.TooManyRequestsError{APIError: core.NewAPIError(429, nil, errors.New(`{"status":429,"title":"Too Many Requests","details":"Rate limit exceeded for DELETE /api/tenants/abc"}`))}, false},
		{"other delete limit wording", &teams.TooManyRequestsError{APIError: core.NewAPIError(429, nil, errors.New(`{"details":"Tenant deletion limit reached"}`))}, false},
		{"unrelated error", errors.New("boom"), false},
		{"nil", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isDeleteLimitError(tt.err); got != tt.want {
				t.Errorf("isDeleteLimitError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDeleteLimitDetail(t *testing.T) {
	want := "The tenant tn_1 could not be deleted because the daily tenant delete limit for this team has been reached. Wait until the limit resets, then run terraform apply (or terraform destroy) again. The tenant still exists and remains in state."
	if got := deleteLimitDetail("tn_1"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

const productionDeleteBody = `{"status":403,"type":"FORBIDDEN_ENVIRONMENT_FOR_DELETION","title":"Only staging/development tenants can be deleted. Current tag: production"}`

func TestIsForbiddenDeletionError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"production tenant", &teams.ForbiddenError{APIError: core.NewAPIError(403, nil, errors.New(productionDeleteBody))}, true},
		{"plain permission error", &teams.ForbiddenError{APIError: core.NewAPIError(403, nil, errors.New(`{"status":403,"title":"Forbidden"}`))}, false},
		{"unrelated error", errors.New("boom"), false},
		{"nil", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isForbiddenDeletionError(tt.err); got != tt.want {
				t.Errorf("isForbiddenDeletionError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestForbiddenDeletionDetail(t *testing.T) {
	err := &teams.ForbiddenError{APIError: core.NewAPIError(403, nil, errors.New(productionDeleteBody))}
	want := "The tenant tn_1 could not be deleted: Only staging/development tenants can be deleted. Current tag: production. " +
		"To delete it, first change its environment tag to development in the Auth0 dashboard, then run terraform apply (or terraform destroy) again. " +
		"The tenant still exists and remains in state. " +
		"If you no longer want Terraform to manage it, remove it from state with terraform state rm."
	if got := forbiddenDeletionDetail("tn_1", err); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
