package tenant

import (
	"context"
	"fmt"

	"github.com/auth0/teams-go/client"
	"github.com/auth0/terraform-provider-teams/internal/common"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = &TenantDataSource{}
	_ datasource.DataSourceWithConfigure = &TenantDataSource{}
)

func NewDataSource() datasource.DataSource {
	return &TenantDataSource{}
}

type TenantDataSource struct {
	client *client.Teams
}

func (d *TenantDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tenant"
}

func (d *TenantDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resourceSchema := tenantResourceSchema()
	resp.Schema = common.DataSourceSchemaFromResource(resourceSchema, common.DataSourceSchemaOpts{
		Required: []string{"id"},
		// admin_email is never returned by the tenant GET API, so it would always
		// be null on a data source read. It is restored from resource state on
		// the managed resource.
		Exclude: []string{"admin_email"},
	})
	resp.Schema.MarkdownDescription = "Retrieves information about a tenant in the Auth0 Teams organization."
}

func (d *TenantDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, ok := req.ProviderData.(*client.Teams)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected DataSource Configure Type",
			fmt.Sprintf("Expected *client.Teams, got: %T", req.ProviderData),
		)
		return
	}

	d.client = c
}

func (d *TenantDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TenantDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Reading tenant", map[string]any{"tenant_id": config.ID.ValueString()})
	getResp, err := d.client.Tenants.Get(ctx, config.ID.ValueString())
	if err != nil {
		common.AddAPIError(&resp.Diagnostics, "Failed to retrieve tenant", err)
		return
	}

	state := flattenGetResponseDataSource(getResp)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}
