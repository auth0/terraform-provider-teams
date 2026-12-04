package tenant

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type TenantModel struct {
	ID             types.String   `tfsdk:"id"`
	TenantName     types.String   `tfsdk:"tenant_name"`
	AdminEmail     types.String   `tfsdk:"admin_email"`
	Domain         types.String   `tfsdk:"domain"`
	Environment    types.String   `tfsdk:"environment"`
	Locality       types.String   `tfsdk:"locality"`
	EnvironmentTag types.String   `tfsdk:"environment_tag"`
	CreatedAt      types.String   `tfsdk:"created_at"`
	Timeouts       timeouts.Value `tfsdk:"timeouts"`
}

// TenantDataSourceModel mirrors TenantModel but omits the attributes the tenant
// GET API never returns (admin_email), which are excluded from the data source
// schema. Keeping struct fields in sync with the schema is required, otherwise
// State.Set fails on the unmatched fields.
type TenantDataSourceModel struct {
	ID             types.String `tfsdk:"id"`
	TenantName     types.String `tfsdk:"tenant_name"`
	Domain         types.String `tfsdk:"domain"`
	Environment    types.String `tfsdk:"environment"`
	Locality       types.String `tfsdk:"locality"`
	EnvironmentTag types.String `tfsdk:"environment_tag"`
	CreatedAt      types.String `tfsdk:"created_at"`
}
