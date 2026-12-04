package tenants

import (
	"context"
	"fmt"
	"time"

	teams "github.com/auth0/teams-go"
	"github.com/auth0/teams-go/client"
	"github.com/auth0/terraform-provider-teams/internal/common"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &TenantsDataSource{}
	_ datasource.DataSourceWithConfigure = &TenantsDataSource{}
)

func NewDataSource() datasource.DataSource {
	return &TenantsDataSource{}
}

type TenantsDataSource struct {
	client *client.Teams
}

func (d *TenantsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tenants"
}

func (d *TenantsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Retrieves the list of tenants in the Auth0 Teams organization. " +
			"If the private cloud beta is enabled for the team, both public and private tenants are returned.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Placeholder identifier.",
				Computed:            true,
			},
			"max_results": schema.Int64Attribute{
				MarkdownDescription: "Maximum number of results to return. Fetches all pages until this limit is reached. Defaults to all.",
				Optional:            true,
			},
			"environment": schema.StringAttribute{
				MarkdownDescription: "Filter results to tenants in the given environment (private cloud).",
				Optional:            true,
			},
			"environment_tag": schema.StringAttribute{
				MarkdownDescription: "Filter results to tenants with the given environment tag (public cloud). One of `development`, `production`, or `staging`.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("development", "production", "staging"),
				},
			},
			"locality": schema.StringAttribute{
				MarkdownDescription: "Filter results to tenants in the given locality or region.",
				Optional:            true,
			},
			"sort": schema.StringAttribute{
				MarkdownDescription: "Sort order for the results, expressed as `created_at:1` (oldest first) or `created_at:-1` (newest first).",
				Optional:            true,
			},
			"tenants": schema.ListNestedAttribute{
				MarkdownDescription: "List of tenants.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"tenant_id": schema.StringAttribute{
							MarkdownDescription: "The unique identifier of the tenant.",
							Computed:            true,
						},
						"tenant_name": schema.StringAttribute{
							MarkdownDescription: "The name of the tenant.",
							Computed:            true,
						},
						"domain": schema.StringAttribute{
							MarkdownDescription: "The domain of the tenant.",
							Computed:            true,
						},
						"environment": schema.StringAttribute{
							MarkdownDescription: "The environment of the tenant (private cloud).",
							Computed:            true,
						},
						"locality": schema.StringAttribute{
							MarkdownDescription: "The locality or region of the tenant.",
							Computed:            true,
						},
						"environment_tag": schema.StringAttribute{
							MarkdownDescription: "The environment tag of the tenant (public cloud).",
							Computed:            true,
						},
						"created_at": schema.StringAttribute{
							MarkdownDescription: "The timestamp when the tenant was created.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *TenantsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *TenantsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TenantsModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	maxResults := int64(0)
	if !config.MaxResults.IsNull() && !config.MaxResults.IsUnknown() {
		maxResults = config.MaxResults.ValueInt64()
	}

	params := &teams.ListTenantsRequestParameters{}
	params.Take = common.PageTake(maxResults)
	if v := config.Environment; !v.IsNull() && !v.IsUnknown() {
		params.Environment = new(v.ValueString())
	}
	if v := config.EnvironmentTag; !v.IsNull() && !v.IsUnknown() {
		params.EnvironmentTag = teams.EnvironmentTypeEnum(v.ValueString()).Ptr()
	}
	if v := config.Locality; !v.IsNull() && !v.IsUnknown() {
		params.Locality = new(v.ValueString())
	}
	if v := config.Sort; !v.IsNull() && !v.IsUnknown() {
		params.Sort = new(v.ValueString())
	}

	page, err := d.client.Tenants.List(ctx, params)
	if err != nil {
		common.AddAPIError(&resp.Diagnostics, "Failed to list tenants", err)
		return
	}

	items := make([]TenantItem, 0)
	iter := page.Iterator()
	for iter.Next(ctx) {
		t := iter.Current()
		items = append(items, TenantItem{
			TenantID:       types.StringValue(t.GetTenantID()),
			TenantName:     types.StringValue(t.GetTenantName()),
			Domain:         types.StringValue(t.GetDomain()),
			Environment:    types.StringValue(t.GetEnvironment()),
			Locality:       types.StringValue(t.GetLocality()),
			EnvironmentTag: types.StringValue(string(t.GetEnvironmentTag())),
			CreatedAt:      types.StringValue(t.GetCreatedAt().Format(time.RFC3339)),
		})

		// Break as soon as the cap is reached, before the loop calls Next()
		// again. The iterator prefetches the next page on Next(), so checking
		// after the append (rather than at the top) avoids fetching a page we
		// would only discard.
		if maxResults > 0 && int64(len(items)) >= maxResults {
			break
		}
	}
	if err := iter.Err(); err != nil {
		common.AddAPIError(&resp.Diagnostics, "Failed to paginate tenants", err)
		return
	}

	state := TenantsModel{
		ID:             types.StringValue("tenants"),
		MaxResults:     config.MaxResults,
		Environment:    config.Environment,
		EnvironmentTag: config.EnvironmentTag,
		Locality:       config.Locality,
		Sort:           config.Sort,
		Tenants:        items,
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}
