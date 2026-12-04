package provider

import (
	"context"
	"os"
	"strconv"

	"github.com/auth0/terraform-provider-teams/internal/common"
	"github.com/auth0/terraform-provider-teams/internal/services/tenant"
	"github.com/auth0/terraform-provider-teams/internal/services/tenants"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ provider.Provider                  = (*Auth0TeamsProvider)(nil)
	_ provider.ProviderWithListResources = (*Auth0TeamsProvider)(nil)
)

type Auth0TeamsProvider struct {
	version string
}

type Auth0TeamsProviderModel struct {
	TeamSlug types.String `tfsdk:"team_slug"`
	BaseURL  types.String `tfsdk:"base_url"`
	APIToken types.String `tfsdk:"api_token"`
	Debug    types.Bool   `tfsdk:"debug"`
	// TODO(post-EA): re-enable M2M (client credentials) auth
	// TenantDomain types.String `tfsdk:"tenant_domain"`
	// ClientID     types.String `tfsdk:"client_id"`
	// ClientSecret types.String `tfsdk:"client_secret"`
	// Audience     types.String `tfsdk:"audience"`
}

func (p *Auth0TeamsProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "teams"
	resp.Version = p.version
}

func (p *Auth0TeamsProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Auth0 Teams Terraform Provider",
		Attributes: map[string]schema.Attribute{
			"team_slug": schema.StringAttribute{
				MarkdownDescription: "Auth0 Teams team slug. Required, either here or through the " +
					"AUTH0_TEAMS_TEAM_SLUG environment variable.",
				Optional: true,
			},
			// TODO(post-EA): re-enable M2M (client credentials) auth
			// "tenant_domain": schema.StringAttribute{
			// 	MarkdownDescription: "Auth0 tenant domain used to obtain access tokens (e.g. `acme.us.auth0.com`). Required when using client credentials. Can be set via AUTH0_TEAMS_TENANT_DOMAIN environment variable.",
			// 	Optional:            true,
			// },
			"base_url": schema.StringAttribute{
				MarkdownDescription: "Auth0 Teams API base URL. Can be set via AUTH0_TEAMS_BASE_URL environment variable.",
				Optional:            true,
			},
			"api_token": schema.StringAttribute{
				MarkdownDescription: "Static Auth0 Teams API token. Can be set via AUTH0_TEAMS_API_TOKEN environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			// TODO(post-EA): re-enable M2M (client credentials) auth
			// "client_id": schema.StringAttribute{
			// 	MarkdownDescription: "OAuth2 client ID for machine-to-machine (client credentials) authentication. Requires client_secret and tenant_domain. Can be set via AUTH0_TEAMS_CLIENT_ID environment variable.",
			// 	Optional:            true,
			// },
			// "client_secret": schema.StringAttribute{
			// 	MarkdownDescription: "OAuth2 client secret for machine-to-machine (client credentials) authentication. Requires client_id and tenant_domain. Can be set via AUTH0_TEAMS_CLIENT_SECRET environment variable.",
			// 	Optional:            true,
			// 	Sensitive:           true,
			// },
			// "audience": schema.StringAttribute{
			// 	MarkdownDescription: "Custom OAuth2 token audience for client credentials authentication. Defaults to `https://{team_slug}.teams.auth0.com/api`. Can be set via AUTH0_TEAMS_AUDIENCE environment variable.",
			// 	Optional:            true,
			// },
			"debug": schema.BoolAttribute{
				MarkdownDescription: "Enable verbose logging of API requests and responses for troubleshooting. " +
					"Credential headers are redacted. The output is written to the provider log stream, so it is only " +
					"visible when Terraform provider logging is enabled (for example `TF_LOG_PROVIDER=DEBUG`). " +
					"Can be set via the AUTH0_TEAMS_DEBUG environment variable.",
				Optional: true,
			},
		},
	}
}

func (p *Auth0TeamsProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data Auth0TeamsProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Values that come from other resources can be unknown while Terraform is
	// still planning. Report that clearly instead of falling back to the
	// environment and then complaining that the value is missing.
	for _, u := range []struct {
		name    string
		unknown bool
	}{
		{"team_slug", data.TeamSlug.IsUnknown()},
		{"base_url", data.BaseURL.IsUnknown()},
		{"api_token", data.APIToken.IsUnknown()},
		{"debug", data.Debug.IsUnknown()},
	} {
		if u.unknown {
			resp.Diagnostics.AddAttributeError(
				path.Root(u.name),
				"Unknown Auth0 Teams Provider Value",
				"The provider cannot create the Auth0 Teams API client because "+u.name+" is not known yet. "+
					"Set it to a static value, or set the matching AUTH0_TEAMS_* environment variable.",
			)
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	teamSlug := resolve(data.TeamSlug, common.EnvTeamSlug)
	baseURL := resolve(data.BaseURL, common.EnvBaseURL)
	apiToken := resolve(data.APIToken, common.EnvAPIToken)
	// TODO(post-EA): re-enable M2M (client credentials) auth
	// tenantDomain := resolve(data.TenantDomain, common.EnvTenantDomain)
	// clientID := resolve(data.ClientID, common.EnvClientID)
	// clientSecret := resolve(data.ClientSecret, common.EnvClientSecret)
	// audience := resolve(data.Audience, common.EnvAudience)
	debug := resolveBool(data.Debug, common.EnvDebug)

	// TODO(post-EA): re-enable M2M (client credentials) auth
	// usesClientCredentials := clientID != "" || clientSecret != ""

	// Auth-mode validation is done imperatively here rather than via the
	// declarative providervalidator helpers (ExactlyOneOf/Conflicting) because
	// those only inspect HCL config values. They would raise false errors when
	// a user supplies credentials exclusively through AUTH0_TEAMS_* environment
	// variables, which we support as a fallback.
	switch { //nolint:gocritic // single-case switch is intentional until the M2M cases are restored
	// TODO(post-EA): re-enable M2M (client credentials) auth
	// case usesClientCredentials && apiToken != "":
	// 	resp.Diagnostics.AddAttributeError(
	// 		path.Root("client_id"),
	// 		"Conflicting Authentication Methods",
	// 		"Set either api_token (static token) or client_id/client_secret (client credentials), not both. "+
	// 			"These authentication methods are mutually exclusive.",
	// 	)
	// case usesClientCredentials:
	// 	if clientID == "" {
	// 		resp.Diagnostics.AddAttributeError(
	// 			path.Root("client_id"),
	// 			"Missing Client ID",
	// 			"client_secret was set but client_id is missing. Set the client_id value in the configuration "+
	// 				"or use the AUTH0_TEAMS_CLIENT_ID environment variable.",
	// 		)
	// 	}
	// 	if clientSecret == "" {
	// 		resp.Diagnostics.AddAttributeError(
	// 			path.Root("client_secret"),
	// 			"Missing Client Secret",
	// 			"client_id was set but client_secret is missing. Set the client_secret value in the configuration "+
	// 				"or use the AUTH0_TEAMS_CLIENT_SECRET environment variable.",
	// 		)
	// 	}
	// 	if teamSlug == "" {
	// 		resp.Diagnostics.AddAttributeError(
	// 			path.Root("team_slug"),
	// 			"Missing Team Slug",
	// 			"team_slug is required when using client credentials. Set the team_slug value in the configuration "+
	// 				"or use the AUTH0_TEAMS_TEAM_SLUG environment variable.",
	// 		)
	// 	}
	// 	if tenantDomain == "" {
	// 		resp.Diagnostics.AddAttributeError(
	// 			path.Root("tenant_domain"),
	// 			"Missing Tenant Domain",
	// 			"tenant_domain is required when using client credentials. Set the tenant_domain value in the configuration "+
	// 				"or use the AUTH0_TEAMS_TENANT_DOMAIN environment variable.",
	// 		)
	// 	}
	default:
		if apiToken == "" {
			resp.Diagnostics.AddAttributeError(
				path.Root("api_token"),
				"Missing Credentials",
				"The provider requires an API token. Set api_token in the configuration or use the "+
					"AUTH0_TEAMS_API_TOKEN environment variable.",
			)
		}
		if teamSlug == "" {
			resp.Diagnostics.AddAttributeError(
				path.Root("team_slug"),
				"Missing Team Slug",
				"team_slug is required. Set the team_slug value in the configuration or use the AUTH0_TEAMS_TEAM_SLUG "+
					"environment variable. base_url is an optional override and does not replace team_slug.",
			)
		}
	}

	if resp.Diagnostics.HasError() {
		return
	}

	cfg := common.Config{
		TeamSlug: teamSlug,
		BaseURL:  baseURL,
		APIToken: apiToken,
		Debug:    debug,
		// TODO(post-EA): re-enable M2M (client credentials) auth
		// TenantDomain: tenantDomain,
		// ClientID:     clientID,
		// ClientSecret: clientSecret,
		// Audience:     audience,
	}

	teamsClient, err := common.NewTeamsClient(cfg)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Auth0 Teams API Client",
			err.Error(),
		)
		return
	}

	resp.DataSourceData = teamsClient
	resp.ResourceData = teamsClient
	resp.ListResourceData = teamsClient
}

func (p *Auth0TeamsProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		tenant.NewResource,
	}
}

func (p *Auth0TeamsProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		tenant.NewDataSource,
		tenants.NewDataSource,
	}
}

func (p *Auth0TeamsProvider) ListResources(ctx context.Context) []func() list.ListResource {
	return []func() list.ListResource{
		tenant.NewListResource,
	}
}

func resolve(v types.String, envVar string) string {
	if v.IsNull() || v.IsUnknown() {
		return os.Getenv(envVar)
	}
	return v.ValueString()
}

// resolveBool returns the configured bool, or parses the environment variable
// when the config value is null/unknown. Any value other than a truthy string
// (1, t, T, TRUE, true, True) is treated as false.
func resolveBool(v types.Bool, envVar string) bool {
	if v.IsNull() || v.IsUnknown() {
		b, _ := strconv.ParseBool(os.Getenv(envVar))
		return b
	}
	return v.ValueBool()
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &Auth0TeamsProvider{
			version: version,
		}
	}
}
