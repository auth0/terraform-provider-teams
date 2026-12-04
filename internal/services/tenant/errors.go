package tenant

import (
	"fmt"
	"strings"

	"github.com/auth0/terraform-provider-teams/internal/common"
)

// The Teams API reports why a tenant deletion was refused with an error code.
// Each code is matched against the full error text rather than a specific body
// field or status code, so it is found wherever the API places it in the
// response.
const (
	// deleteLimitCode means the team has used up its daily tenant delete allowance.
	deleteLimitCode = "DAILY_DELETE_TENANT_LIMIT_REACHED"
	// forbiddenDeletionCode means the tenant cannot be deleted because of its
	// environment tag, for example a production tenant.
	forbiddenDeletionCode = "FORBIDDEN_ENVIRONMENT_FOR_DELETION"
)

// isDeleteLimitError reports whether err was caused by the daily tenant delete
// limit rather than by ordinary request rate limiting or another failure.
func isDeleteLimitError(err error) bool {
	return err != nil && strings.Contains(err.Error(), deleteLimitCode)
}

// deleteLimitDetail builds the diagnostic detail for a blocked tenant deletion.
func deleteLimitDetail(tenantID string) string {
	return fmt.Sprintf("The tenant %s could not be deleted because the daily tenant delete limit for this team "+
		"has been reached. Wait until the limit resets, then run terraform apply (or terraform destroy) again. "+
		"The tenant still exists and remains in state.", tenantID)
}

// isForbiddenDeletionError reports whether err was caused by the API refusing
// to delete a tenant because of its environment tag.
func isForbiddenDeletionError(err error) bool {
	return err != nil && strings.Contains(err.Error(), forbiddenDeletionCode)
}

// forbiddenDeletionDetail builds the diagnostic detail for a refused tenant
// deletion, using the reason the API gave.
func forbiddenDeletionDetail(tenantID string, err error) string {
	reason := strings.TrimRight(common.APIErrorMessage(err), ". ")
	return fmt.Sprintf("The tenant %s could not be deleted: %s. "+
		"To delete it, first change its environment tag to development in the Auth0 dashboard, then run terraform apply (or terraform destroy) again. "+
		"The tenant still exists and remains in state. "+
		"If you no longer want Terraform to manage it, remove it from state with terraform state rm.", tenantID, reason)
}
