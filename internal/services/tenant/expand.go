package tenant

import (
	teams "github.com/auth0/teams-go"
)

// createdTenantID extracts the tenant ID from the create response, which is the
// same flat shape for both public and private cloud tenants.
func createdTenantID(resp *teams.CreateTenantsResponseContent) string {
	return resp.GetTenantID()
}

// expandCreateRequest selects the cloud payload by which field the user set.
// A set environment means a private cloud tenant; otherwise (locality set) it
// is a public cloud tenant. The schema's ConflictsWith/AtLeastOneOf validators
// guarantee exactly one of the two is configured.
func expandCreateRequest(model TenantModel) *teams.CreateTenantsRequestContent {
	if !model.Environment.IsNull() && !model.Environment.IsUnknown() && model.Environment.ValueString() != "" {
		return &teams.CreateTenantsRequestContent{
			PrivateCloudPayload: expandPrivatePayload(model),
		}
	}
	return &teams.CreateTenantsRequestContent{
		PublicCloudPayload: expandPublicPayload(model),
	}
}

func expandPublicPayload(model TenantModel) *teams.PublicCloudPayload {
	payload := &teams.PublicCloudPayload{}
	payload.SetAdminEmail(model.AdminEmail.ValueString())
	payload.SetLocality(model.Locality.ValueString())

	if !model.TenantName.IsNull() && !model.TenantName.IsUnknown() {
		name := model.TenantName.ValueString()
		payload.SetTenantName(&name)
	}

	if !model.EnvironmentTag.IsNull() && !model.EnvironmentTag.IsUnknown() {
		tag := teams.EnvironmentTypeEnum(model.EnvironmentTag.ValueString())
		payload.SetEnvironmentTag(&tag)
	}

	return payload
}

func expandPrivatePayload(model TenantModel) *teams.PrivateCloudPayload {
	payload := &teams.PrivateCloudPayload{}
	payload.SetAdminEmail(model.AdminEmail.ValueString())
	payload.SetEnvironment(model.Environment.ValueString())

	if !model.TenantName.IsNull() && !model.TenantName.IsUnknown() {
		name := model.TenantName.ValueString()
		payload.SetTenantName(&name)
	}

	return payload
}
