package tenants

import "github.com/hashicorp/terraform-plugin-framework/types"

type TenantsModel struct {
	ID             types.String `tfsdk:"id"`
	MaxResults     types.Int64  `tfsdk:"max_results"`
	Environment    types.String `tfsdk:"environment"`
	EnvironmentTag types.String `tfsdk:"environment_tag"`
	Locality       types.String `tfsdk:"locality"`
	Sort           types.String `tfsdk:"sort"`
	Tenants        []TenantItem `tfsdk:"tenants"`
}

type TenantItem struct {
	TenantID       types.String `tfsdk:"tenant_id"`
	TenantName     types.String `tfsdk:"tenant_name"`
	Domain         types.String `tfsdk:"domain"`
	Environment    types.String `tfsdk:"environment"`
	Locality       types.String `tfsdk:"locality"`
	EnvironmentTag types.String `tfsdk:"environment_tag"`
	CreatedAt      types.String `tfsdk:"created_at"`
}
