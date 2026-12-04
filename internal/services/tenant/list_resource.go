package tenant

import (
	"context"
	"fmt"

	teams "github.com/auth0/teams-go"
	"github.com/auth0/teams-go/client"
	"github.com/auth0/terraform-provider-teams/internal/common"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ list.ListResource              = &TenantListResource{}
	_ list.ListResourceWithConfigure = &TenantListResource{}
)

// NewListResource returns the list resource behind `terraform query`, which
// discovers existing tenants so they can be imported. It requires Terraform 1.14
// or later.
func NewListResource() list.ListResource {
	return &TenantListResource{}
}

type TenantListResource struct {
	client *client.Teams
}

// TenantListModel is the configuration of a `list "teams_tenant"` block.
type TenantListModel struct {
	Environment    types.String `tfsdk:"environment"`
	EnvironmentTag types.String `tfsdk:"environment_tag"`
	Locality       types.String `tfsdk:"locality"`
	Sort           types.String `tfsdk:"sort"`
}

func (l *TenantListResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tenant"
}

func (l *TenantListResource) ListResourceConfigSchema(ctx context.Context, req list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema = listschema.Schema{
		MarkdownDescription: "Lists tenants in the Auth0 Teams organization so they can be imported with `terraform query`.",
		Attributes: map[string]listschema.Attribute{
			"environment": listschema.StringAttribute{
				MarkdownDescription: "Only list tenants in the given environment (private cloud).",
				Optional:            true,
			},
			"environment_tag": listschema.StringAttribute{
				MarkdownDescription: "Only list tenants with the given environment tag (public cloud). One of `development`, `production`, or `staging`.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("development", "production", "staging"),
				},
			},
			"locality": listschema.StringAttribute{
				MarkdownDescription: "Only list tenants in the given locality or region.",
				Optional:            true,
			},
			"sort": listschema.StringAttribute{
				MarkdownDescription: "Sort order for the results, expressed as `created_at:1` (oldest first) or `created_at:-1` (newest first).",
				Optional:            true,
			},
		},
	}
}

func (l *TenantListResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, ok := req.ProviderData.(*client.Teams)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected List Resource Configure Type",
			fmt.Sprintf("Expected *client.Teams, got: %T", req.ProviderData),
		)
		return
	}

	l.client = c
}

func (l *TenantListResource) List(ctx context.Context, req list.ListRequest, stream *list.ListResultsStream) {
	var config TenantListModel
	if diags := req.Config.Get(ctx, &config); diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	params := &teams.ListTenantsRequestParameters{}
	params.Take = common.PageTake(req.Limit)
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

	stream.Results = func(push func(list.ListResult) bool) {
		tflog.Debug(ctx, "Listing tenants")

		page, err := l.client.Tenants.List(ctx, params)
		if err != nil {
			result := req.NewListResult(ctx)
			common.AddAPIError(&result.Diagnostics, "Failed to list tenants", err)
			push(result)
			return
		}

		var count int64
		iter := page.Iterator()
		for iter.Next(ctx) {
			t := iter.Current()

			result := req.NewListResult(ctx)
			result.DisplayName = t.GetTenantName()
			if result.DisplayName == "" {
				result.DisplayName = t.GetTenantID()
			}

			result.Diagnostics.Append(result.Identity.SetAttribute(ctx, path.Root("id"), t.GetTenantID())...)
			if req.IncludeResource {
				result.Diagnostics.Append(result.Resource.Set(ctx, listResultModel(t))...)
			}

			if !push(result) {
				return
			}

			// Stop at the limit before the loop calls Next() again, because
			// Next() prefetches the following page.
			count++
			if req.Limit > 0 && count >= req.Limit {
				return
			}
		}
		if err := iter.Err(); err != nil {
			result := req.NewListResult(ctx)
			common.AddAPIError(&result.Diagnostics, "Failed to paginate tenants", err)
			push(result)
		}
	}
}

// listResultModel maps a listed tenant to the resource model that Terraform uses
// to generate configuration (`terraform query -generate-config-out`).
//
// The list endpoint returns both environment and locality for every tenant, but
// the resource accepts exactly one of them: locality for a public cloud tenant,
// environment for a private cloud tenant. Generated configuration is written
// from the attributes set here, so keeping both would produce a block that fails
// validation. A public tenant has an environment_tag and a private tenant does
// not, so that decides which field is kept. Importing the tenant refreshes it
// through Read, which fills the other field back in as a computed value.
func listResultModel(t tenantFields) TenantModel {
	model := flattenTenantFields(t)
	if model.EnvironmentTag.IsNull() {
		model.Locality = types.StringNull()
	} else {
		model.Environment = types.StringNull()
	}
	return model
}
