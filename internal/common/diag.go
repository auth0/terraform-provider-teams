package common

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	teams "github.com/auth0/teams-go"
	"github.com/auth0/teams-go/core"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func IsNotFound(err error) bool {
	var notFound *teams.NotFoundError
	return errors.As(err, &notFound)
}

func IsConflict(err error) bool {
	var conflict *teams.ConflictError
	return errors.As(err, &conflict)
}

func IsForbidden(err error) bool {
	var forbidden *teams.ForbiddenError
	return errors.As(err, &forbidden)
}

func IsUnauthorized(err error) bool {
	var unauthorized *teams.UnauthorizedError
	return errors.As(err, &unauthorized)
}

func IsRateLimited(err error) bool {
	var tooMany *teams.TooManyRequestsError
	return errors.As(err, &tooMany)
}

func isBadRequest(err error) bool {
	var badRequest *teams.BadRequestError
	return errors.As(err, &badRequest)
}

func isInternalServerError(err error) bool {
	var internal *teams.InternalServerError
	return errors.As(err, &internal)
}

func isServiceUnavailable(err error) bool {
	var unavailable *teams.ServiceUnavailableError
	return errors.As(err, &unavailable)
}

// messageKeys lists the JSON keys that may carry a human readable message in an
// API error body, in order of preference. The Teams API uses RFC 7807 style
// bodies (details, title); the others cover common OAuth and generic shapes.
var messageKeys = []string{"details", "detail", "message", "error_description", "error", "title"}

// APIErrorMessage returns a human readable message for an API error. When the
// error body is JSON, the first non empty string under one of the known message
// keys is returned. Otherwise the raw body, or the error text, is returned
// trimmed. A raw JSON blob is only returned when no message could be found in it.
func APIErrorMessage(err error) string {
	if err == nil {
		return ""
	}

	raw := err.Error()
	var apiErr *core.APIError
	if errors.As(err, &apiErr) && apiErr != nil {
		if inner := apiErr.Unwrap(); inner != nil {
			raw = inner.Error()
		} else {
			raw = ""
		}
	}
	raw = strings.TrimSpace(raw)

	var body map[string]any
	if json.Unmarshal([]byte(raw), &body) == nil {
		for _, key := range messageKeys {
			if s, ok := body[key].(string); ok {
				if s = strings.TrimSpace(s); s != "" {
					return s
				}
			}
		}
	}
	return raw
}

// apiStatusCode returns the HTTP status of an API error, or 0 when err does
// not carry one.
func apiStatusCode(err error) int {
	var apiErr *core.APIError
	if errors.As(err, &apiErr) && apiErr != nil && apiErr.StatusCode != 0 {
		return apiErr.StatusCode
	}
	switch {
	case isBadRequest(err):
		return 400
	case IsUnauthorized(err):
		return 401
	case IsForbidden(err):
		return 403
	case IsNotFound(err):
		return 404
	case IsConflict(err):
		return 409
	case IsRateLimited(err):
		return 429
	case isInternalServerError(err):
		return 500
	case isServiceUnavailable(err):
		return 503
	}
	return 0
}

// trimMessage drops trailing punctuation from an API message so that a sentence
// built around it does not end in doubled periods.
func trimMessage(msg string) string {
	return strings.TrimRight(msg, ". ")
}

// AddAPIError adds a guided error diagnostic for an error returned by the Teams API.
func AddAPIError(diags *diag.Diagnostics, summary string, err error) {
	msg := trimMessage(APIErrorMessage(err))

	switch status := apiStatusCode(err); status {
	case 400:
		diags.AddError(summary, fmt.Sprintf("The API rejected the request: %s. Check the configuration values.", msg))
	case 401:
		diags.AddError(summary, "The Teams API token is invalid or has expired. "+
			"Set a valid api_token in the provider configuration or the AUTH0_TEAMS_API_TOKEN environment variable.")
	case 403:
		diags.AddError(summary, "The Teams API token does not have permission to perform this operation for this team. "+
			"Check the token scopes and the team_slug value.")
	case 404:
		detail := "The resource was not found."
		if msg != "" {
			detail = fmt.Sprintf("The resource was not found: %s.", msg)
		}
		diags.AddError(summary, detail+" Check the id, environment and team_slug values. "+
			"If the tenant was removed outside Terraform, run terraform apply -refresh-only to drop it from state.")
	case 409:
		diags.AddError(summary, fmt.Sprintf("The request conflicts with the current state of the resource. "+
			"It may already exist or may be in the middle of another change: %s.", msg))
	case 429:
		diags.AddError(summary, "The Teams API rate limit was reached and automatic retries were exhausted. "+
			"The API limits each team to 1 write request per second, 10 per hour and 50 per day, and 5 read requests per second. "+
			"Wait for the limit window to reset and run terraform apply again, and consider lowering concurrency with -parallelism=1.")
	case 500, 503:
		diags.AddError(summary, fmt.Sprintf("The Teams API reported a temporary problem. Try again later: %s.", msg))
	case 0:
		diags.AddError(summary, fmt.Sprintf("Unexpected API error: %s", msg))
	default:
		diags.AddError(summary, fmt.Sprintf("Unexpected API error (status %d): %s", status, msg))
	}
}
