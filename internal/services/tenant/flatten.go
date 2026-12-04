package tenant

import (
	"time"

	teams "github.com/auth0/teams-go"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// flattenGetResponse maps a tenant GET response into the model. admin_email is
// write-only and not returned by the API, so it is always null here.
// Cloud-inapplicable fields are returned empty by the API (for example a private
// tenant omits environment_tag), so empty values are stored as null rather than
// "" to avoid an invalid enum value lingering in state. Whenever the API does
// return a value (including environment_tag), it is written to state as is, so
// a change made in the dashboard shows up on refresh. The attributes are
// Computed + UseStateForUnknown, so an unset config value never produces a diff.
func flattenGetResponse(resp *teams.GetTenantsResponseContent) TenantModel {
	return flattenTenantFields(resp)
}

// tenantFields is the set of getters shared by the tenant GET response and the
// tenant list item, so both map to the resource model the same way.
type tenantFields interface {
	GetTenantID() string
	GetTenantName() string
	GetDomain() string
	GetEnvironment() string
	GetLocality() string
	GetEnvironmentTag() teams.EnvironmentTypeEnum
	GetCreatedAt() teams.CreatedAt
}

// nullTimeouts is a typed null timeouts block. The zero timeouts.Value has no
// attribute types, so it cannot be written to state.
func nullTimeouts() timeouts.Value {
	return timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
		"create": types.StringType,
		"delete": types.StringType,
	})}
}

func flattenTenantFields(resp tenantFields) TenantModel {
	return TenantModel{
		Timeouts:       nullTimeouts(),
		ID:             types.StringValue(resp.GetTenantID()),
		TenantName:     stringOrNull(resp.GetTenantName()),
		AdminEmail:     types.StringNull(),
		Domain:         stringOrNull(resp.GetDomain()),
		Environment:    stringOrNull(resp.GetEnvironment()),
		Locality:       stringOrNull(resp.GetLocality()),
		EnvironmentTag: stringOrNull(string(resp.GetEnvironmentTag())),
		CreatedAt:      types.StringValue(resp.GetCreatedAt().Format(time.RFC3339)),
	}
}

// stringOrNull returns a null string value for empty input so that fields the
// API omits for a given cloud do not land in state as "".
func stringOrNull(v string) types.String {
	if v == "" {
		return types.StringNull()
	}
	return types.StringValue(v)
}

// flattenGetResponseDataSource maps a tenant GET response into the data source
// model, which omits the attributes the API never returns (admin_email).
func flattenGetResponseDataSource(resp *teams.GetTenantsResponseContent) TenantDataSourceModel {
	// Cloud-inapplicable fields come back empty from the API (a private tenant
	// omits environment_tag, a public tenant's environment is server-assigned),
	// so store empty values as null rather than "" to match the resource.
	return TenantDataSourceModel{
		ID:             types.StringValue(resp.GetTenantID()),
		TenantName:     stringOrNull(resp.GetTenantName()),
		Domain:         stringOrNull(resp.GetDomain()),
		Environment:    stringOrNull(resp.GetEnvironment()),
		Locality:       stringOrNull(resp.GetLocality()),
		EnvironmentTag: stringOrNull(string(resp.GetEnvironmentTag())),
		CreatedAt:      types.StringValue(resp.GetCreatedAt().Format(time.RFC3339)),
	}
}
