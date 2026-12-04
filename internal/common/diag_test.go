package common

import (
	"errors"
	"strings"
	"testing"

	teams "github.com/auth0/teams-go"
	"github.com/auth0/teams-go/core"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func apiErr(status int) *core.APIError {
	return core.NewAPIError(status, nil, errors.New("boom"))
}

func TestErrorClassifiers(t *testing.T) {
	notFound := &teams.NotFoundError{APIError: apiErr(404)}
	conflict := &teams.ConflictError{APIError: apiErr(409)}
	forbidden := &teams.ForbiddenError{APIError: apiErr(403)}
	unauthorized := &teams.UnauthorizedError{APIError: apiErr(401)}
	tooMany := &teams.TooManyRequestsError{APIError: apiErr(429)}
	other := errors.New("some other error")

	tests := []struct {
		name string
		fn   func(error) bool
		match,
		nonMatch error
	}{
		{"IsNotFound", IsNotFound, notFound, conflict},
		{"IsConflict", IsConflict, conflict, notFound},
		{"IsForbidden", IsForbidden, forbidden, notFound},
		{"IsUnauthorized", IsUnauthorized, unauthorized, notFound},
		{"IsRateLimited", IsRateLimited, tooMany, notFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.fn(tt.match) {
				t.Errorf("%s did not match its error type", tt.name)
			}
			if tt.fn(tt.nonMatch) {
				t.Errorf("%s matched the wrong error type", tt.name)
			}
			if tt.fn(other) {
				t.Errorf("%s matched an unrelated error", tt.name)
			}
			if tt.fn(nil) {
				t.Errorf("%s matched nil", tt.name)
			}
		})
	}
}

func apiErrBody(status int, body string) *core.APIError {
	return core.NewAPIError(status, nil, errors.New(body))
}

func TestAPIErrorMessage(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"nil", nil, ""},
		{"rfc7807 details", &teams.BadRequestError{APIError: apiErrBody(400, `{"status":"400","type":"x","title":"Bad Request","details":"name is too long"}`)}, "name is too long"},
		{"rfc7807 title only", &teams.NotFoundError{APIError: apiErrBody(404, `{"status":"404","type":"x","title":"Not Found"}`)}, "Not Found"},
		{"message key", apiErrBody(500, `{"message":"something broke"}`), "something broke"},
		{"error key", apiErrBody(500, `{"error":"invalid_token"}`), "invalid_token"},
		{"error_description preferred over error", apiErrBody(401, `{"error":"invalid_token","error_description":"The token expired"}`), "The token expired"},
		{"empty details falls through", apiErrBody(409, `{"details":"  ","message":"already exists"}`), "already exists"},
		{"non string error key skipped", apiErrBody(500, `{"error":{"code":1},"message":"nested"}`), "nested"},
		{"plain text body", apiErrBody(502, "  upstream down\n"), "upstream down"},
		{"json without known keys keeps raw body", apiErrBody(500, `{"foo":"bar"}`), `{"foo":"bar"}`},
		{"api error with nil cause", core.NewAPIError(500, nil, nil), ""},
		{"non api error", errors.New("  kaboom "), "kaboom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := APIErrorMessage(tt.err); got != tt.want {
				t.Errorf("APIErrorMessage() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAddAPIError(t *testing.T) {
	const body = `{"status":"x","type":"t","title":"Some Title","details":"the detailed reason."}`
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"bad request", &teams.BadRequestError{APIError: apiErrBody(400, body)},
			"The API rejected the request: the detailed reason. Check the configuration values."},
		{"unauthorized", &teams.UnauthorizedError{APIError: apiErrBody(401, body)},
			"The Teams API token is invalid or has expired. Set a valid api_token in the provider configuration or the AUTH0_TEAMS_API_TOKEN environment variable."},
		{"forbidden", &teams.ForbiddenError{APIError: apiErrBody(403, body)},
			"The Teams API token does not have permission to perform this operation for this team. Check the token scopes and the team_slug value."},
		{"not found", &teams.NotFoundError{APIError: apiErrBody(404, body)},
			"The resource was not found: the detailed reason. Check the id, environment and team_slug values. If the tenant was removed outside Terraform, run terraform apply -refresh-only to drop it from state."},
		{"conflict", &teams.ConflictError{APIError: apiErrBody(409, body)},
			"The request conflicts with the current state of the resource. It may already exist or may be in the middle of another change: the detailed reason."},
		{"rate limited", &teams.TooManyRequestsError{APIError: apiErrBody(429, body)},
			"The Teams API rate limit was reached and automatic retries were exhausted. The API limits each team to 1 write request per second, 10 per hour and 50 per day, and 5 read requests per second. Wait for the limit window to reset and run terraform apply again, and consider lowering concurrency with -parallelism=1."},
		{"internal server error", &teams.InternalServerError{APIError: apiErrBody(500, body)},
			"The Teams API reported a temporary problem. Try again later: the detailed reason."},
		{"service unavailable", &teams.ServiceUnavailableError{APIError: apiErrBody(503, body)},
			"The Teams API reported a temporary problem. Try again later: the detailed reason."},
		{"unrecognized status", apiErrBody(418, `{"message":"teapot"}`),
			"Unexpected API error (status 418): teapot"},
		{"typed error without status on the wrapped error", &teams.ConflictError{APIError: apiErr(0)},
			"The request conflicts with the current state of the resource. It may already exist or may be in the middle of another change: boom."},
		{"generic", errors.New("kaboom"), "Unexpected API error: kaboom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diags diag.Diagnostics
			AddAPIError(&diags, "Failed", tt.err)
			if !diags.HasError() {
				t.Fatalf("expected an error diagnostic")
			}
			e := diags.Errors()[0]
			if e.Summary() != "Failed" {
				t.Errorf("summary = %q, want %q", e.Summary(), "Failed")
			}
			if e.Detail() != tt.want {
				t.Errorf("detail = %q, want %q", e.Detail(), tt.want)
			}
			if strings.Contains(e.Detail(), "{") {
				t.Errorf("detail %q contains a raw JSON blob", e.Detail())
			}
		})
	}
}
