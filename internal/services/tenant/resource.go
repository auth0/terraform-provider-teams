package tenant

import (
	"context"
	"fmt"
	"time"

	"github.com/auth0/teams-go/client"
	"github.com/auth0/terraform-provider-teams/internal/common"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                     = &TenantResource{}
	_ resource.ResourceWithConfigure        = &TenantResource{}
	_ resource.ResourceWithImportState      = &TenantResource{}
	_ resource.ResourceWithIdentity         = &TenantResource{}
	_ resource.ResourceWithConfigValidators = &TenantResource{}
)

const (
	defaultCreateTimeout = 10 * time.Minute
	defaultDeleteTimeout = 10 * time.Minute
)

func NewResource() resource.Resource {
	return &TenantResource{}
}

type TenantResource struct {
	client *client.Teams
}

func (r *TenantResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tenant"
}

func (r *TenantResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = tenantResourceSchema()
	// Timeouts apply to the resource only, so they are added here rather than in
	// tenantResourceSchema, which the data source schema is also derived from.
	resp.Schema.Attributes["timeouts"] = timeouts.Attributes(ctx, timeouts.Opts{Create: true, Delete: true})
}

func tenantResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Manages a tenant in the Auth0 Teams organization. " +
			"A tenant is provisioned in either the public cloud or a private cloud. Set `locality` to provision a " +
			"public cloud tenant, or set `environment` to provision a private cloud tenant. Exactly one of the two " +
			"must be set. " +
			"This resource supports create and delete only. All configurable attributes are immutable after creation; " +
			"changing one is rejected at plan time so the tenant is never destroyed implicitly. To change an immutable " +
			"attribute, delete the tenant and create a new one.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The unique identifier of the tenant.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"tenant_name": schema.StringAttribute{
				MarkdownDescription: "The name of the tenant. Immutable after creation.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					common.ImmutableString("tenant_name"),
				},
			},
			"admin_email": schema.StringAttribute{
				MarkdownDescription: "The admin email address for the tenant. Required when creating a tenant. " +
					"This is a write-only attribute: it is sent to the API once at creation time and is never " +
					"stored in the plan or state, so it is not returned by the API, cannot be imported, and " +
					"changing it later has no effect. Optional in config so a tenant can be imported and deleted " +
					"without it.",
				Optional:  true,
				WriteOnly: true,
				Validators: []validator.String{
					common.EmailValidator(),
				},
			},
			"domain": schema.StringAttribute{
				MarkdownDescription: "The domain of the tenant.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"environment": schema.StringAttribute{
				MarkdownDescription: "The environment of the tenant. Set this to provision a private cloud tenant, where it " +
					"selects the target private cloud environment. Conflicts with `locality` and `environment_tag`, which " +
					"apply to public cloud tenants only. Exactly one of `environment` or `locality` must be set. " +
					"Computed (server-assigned) for public cloud tenants. Immutable after creation.",
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					common.ImmutableString("environment"),
				},
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("environment_tag")),
				},
			},
			"locality": schema.StringAttribute{
				MarkdownDescription: "The locality or region of the tenant. Set this to provision a public cloud tenant. " +
					"Conflicts with `environment`, which applies to private cloud tenants only. Exactly one of `locality` " +
					"or `environment` must be set. Immutable after creation.",
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					common.ImmutableString("locality"),
				},
			},
			"environment_tag": schema.StringAttribute{
				MarkdownDescription: "The environment tag for the tenant. Must be one of: development, production, staging. " +
					"Applies to public cloud tenants only, so it conflicts with `environment`. If not set, the value is read " +
					"from the API. Changes made in the Auth0 dashboard are picked up on refresh. Immutable after creation.",
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					common.ImmutableString("environment_tag"),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("development", "production", "staging"),
					stringvalidator.ConflictsWith(
						path.MatchRoot("environment"),
					),
				},
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "The timestamp when the tenant was created.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// ConfigValidators enforces that a tenant is either public cloud (locality) or
// private cloud (environment), never both and never neither.
func (r *TenantResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		resourcevalidator.ExactlyOneOf(
			path.MatchRoot("environment"),
			path.MatchRoot("locality"),
		),
	}
}

func (r *TenantResource) IdentitySchema(ctx context.Context, req resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"id": identityschema.StringAttribute{
				RequiredForImport: true,
			},
		},
	}
}

func (r *TenantResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, ok := req.ProviderData.(*client.Teams)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Teams, got: %T", req.ProviderData),
		)
		return
	}

	r.client = c
}

func (r *TenantResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TenantModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// admin_email is write-only, so it is null in the plan and must be read
	// from the configuration.
	var adminEmail types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("admin_email"), &adminEmail)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// admin_email is optional in the schema so a tenant can be imported and
	// deleted without it, but the create API requires it.
	if adminEmail.IsNull() || adminEmail.ValueString() == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("admin_email"),
			"Missing Required Attribute",
			"admin_email is required when creating a tenant.",
		)
		return
	}
	plan.AdminEmail = adminEmail

	createTimeout, diags := plan.Timeouts.Create(ctx, defaultCreateTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	tflog.Debug(ctx, "Creating tenant")
	createResp, err := r.client.Tenants.Create(ctx, expandCreateRequest(plan))
	if err != nil {
		common.AddAPIError(&resp.Diagnostics, "Failed to create tenant", err)
		return
	}

	tenantID := createdTenantID(createResp)
	if tenantID == "" {
		resp.Diagnostics.AddError(
			"Invalid Create Response",
			"The API create response did not contain a tenant ID for either a public or private cloud tenant.",
		)
		return
	}

	// Record the ID before any follow-up call. The tenant now exists remotely
	// and cannot be recreated under the same name, so if the Get below fails
	// Terraform must still track it (tainted) rather than orphan it.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), tenantID)...)
	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.SetAttribute(ctx, path.Root("id"), tenantID)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Info(ctx, "Created tenant", map[string]any{"tenant_id": tenantID})

	getResp, err := r.client.Tenants.Get(ctx, tenantID)
	if err != nil {
		common.AddAPIError(&resp.Diagnostics, "Failed to retrieve created tenant", err)
		return
	}

	state := flattenGetResponse(getResp)
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *TenantResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TenantModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	getResp, err := r.client.Tenants.Get(ctx, state.ID.ValueString())
	if err != nil {
		if common.IsNotFound(err) {
			tflog.Warn(ctx, "Tenant not found, removing from state", map[string]any{"tenant_id": state.ID.ValueString()})
			resp.State.RemoveResource(ctx)
			return
		}
		common.AddAPIError(&resp.Diagnostics, "Failed to retrieve tenant", err)
		return
	}

	updatedState := flattenGetResponse(getResp)
	updatedState.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, updatedState)...)
	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.SetAttribute(ctx, path.Root("id"), getResp.GetTenantID())...)
	}
}

// Update is effectively a no-op. Every user-configurable attribute is either
// guarded by common.ImmutableString, which rejects changes at plan time, or is
// write-only and therefore never produces a diff, so Terraform will never reach
// Update with a real change. This method only satisfies the
// resource.Resource interface.
func (r *TenantResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TenantModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *TenantResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TenantModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteTimeout, diags := state.Timeouts.Delete(ctx, defaultDeleteTimeout)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	tflog.Debug(ctx, "Deleting tenant", map[string]any{"tenant_id": state.ID.ValueString()})
	err := r.client.Tenants.Delete(ctx, state.ID.ValueString())
	if err != nil && !common.IsNotFound(err) {
		if isDeleteLimitError(err) {
			resp.Diagnostics.AddError("Tenant deletion limit reached", deleteLimitDetail(state.ID.ValueString()))
			return
		}
		if isForbiddenDeletionError(err) {
			resp.Diagnostics.AddError("Tenant cannot be deleted", forbiddenDeletionDetail(state.ID.ValueString(), err))
			return
		}
		common.AddAPIError(&resp.Diagnostics, "Failed to delete tenant", err)
		return
	}
}

func (r *TenantResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughWithIdentity(ctx, path.Root("id"), path.Root("id"), req, resp)
}
