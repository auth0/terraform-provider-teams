package provider

import (
	"context"
	"maps"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestProviderMetadata(t *testing.T) {
	p := New("1.2.3")()
	resp := &provider.MetadataResponse{}
	p.Metadata(context.Background(), provider.MetadataRequest{}, resp)

	if resp.TypeName != "teams" {
		t.Errorf("TypeName = %q, want teams", resp.TypeName)
	}
	if resp.Version != "1.2.3" {
		t.Errorf("Version = %q, want 1.2.3", resp.Version)
	}
}

func TestProviderSchema(t *testing.T) {
	p := New("test")()
	resp := &provider.SchemaResponse{}
	p.Schema(context.Background(), provider.SchemaRequest{}, resp)

	// // TODO(post-EA): re-enable M2M (client credentials) auth
	// for _, attr := range []string{"team_slug", "tenant_domain", "base_url", "api_token", "client_id", "client_secret", "audience", "debug"} {
	for _, attr := range []string{"team_slug", "base_url", "api_token", "debug"} {
		if _, ok := resp.Schema.Attributes[attr]; !ok {
			t.Errorf("schema missing attribute %q", attr)
		}
	}
	for _, attr := range []string{"tenant_domain", "client_id", "client_secret", "audience"} {
		if _, ok := resp.Schema.Attributes[attr]; ok {
			t.Errorf("schema unexpectedly exposes attribute %q during Limited EA", attr)
		}
	}
	if resp.Diagnostics.HasError() {
		t.Errorf("unexpected schema diagnostics: %v", resp.Diagnostics.Errors())
	}
}

func TestProviderResourcesAndDataSources(t *testing.T) {
	p := New("test")()
	auth0Provider, ok := p.(*Auth0TeamsProvider)
	if !ok {
		t.Fatalf("New did not return *Auth0TeamsProvider")
	}

	if got := len(auth0Provider.Resources(context.Background())); got != 1 {
		t.Errorf("expected 1 resource, got %d", got)
	}
	if got := len(auth0Provider.DataSources(context.Background())); got != 2 {
		t.Errorf("expected 2 data sources, got %d", got)
	}
}

func TestResolve(t *testing.T) {
	const envVar = "AUTH0_TEAMS_TEST_RESOLVE"

	t.Run("config value takes precedence over env", func(t *testing.T) {
		t.Setenv(envVar, "from-env")
		if got := resolve(types.StringValue("from-config"), envVar); got != "from-config" {
			t.Errorf("got %q, want from-config", got)
		}
	})

	t.Run("null falls back to env", func(t *testing.T) {
		t.Setenv(envVar, "from-env")
		if got := resolve(types.StringNull(), envVar); got != "from-env" {
			t.Errorf("got %q, want from-env", got)
		}
	})

	t.Run("unknown falls back to env", func(t *testing.T) {
		t.Setenv(envVar, "from-env")
		if got := resolve(types.StringUnknown(), envVar); got != "from-env" {
			t.Errorf("got %q, want from-env", got)
		}
	})
}

func TestResolveBool(t *testing.T) {
	const envVar = "AUTH0_TEAMS_TEST_RESOLVE_BOOL"

	t.Run("config value takes precedence", func(t *testing.T) {
		t.Setenv(envVar, "false")
		if !resolveBool(types.BoolValue(true), envVar) {
			t.Error("config true should win over env false")
		}
	})

	t.Run("null reads truthy env", func(t *testing.T) {
		t.Setenv(envVar, "true")
		if !resolveBool(types.BoolNull(), envVar) {
			t.Error("env true should resolve to true")
		}
	})

	t.Run("null with unset env is false", func(t *testing.T) {
		if resolveBool(types.BoolNull(), envVar) {
			t.Error("unset env should resolve to false")
		}
	})

	t.Run("null with non-bool env is false", func(t *testing.T) {
		t.Setenv(envVar, "notabool")
		if resolveBool(types.BoolNull(), envVar) {
			t.Error("non-bool env should resolve to false")
		}
	})
}

func configureRequest(t *testing.T, p provider.Provider, overrides map[string]tftypes.Value) provider.ConfigureRequest {
	t.Helper()
	ctx := context.Background()

	schemaResp := &provider.SchemaResponse{}
	p.Schema(ctx, provider.SchemaRequest{}, schemaResp)

	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("provider schema type is not an object")
	}
	vals := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, typ := range objType.AttributeTypes {
		vals[name] = tftypes.NewValue(typ, nil)
	}
	maps.Copy(vals, overrides)

	return provider.ConfigureRequest{
		Config: tfsdk.Config{Raw: tftypes.NewValue(objType, vals), Schema: schemaResp.Schema},
	}
}

func TestProviderConfigure_unknownValues(t *testing.T) {
	// A credential is available from the environment, so the only problem is the
	// unknown value, which must be reported as such rather than as "missing".
	t.Setenv("AUTH0_TEAMS_TEAM_SLUG", "env-team")
	t.Setenv("AUTH0_TEAMS_API_TOKEN", "env-token")

	for _, attr := range []string{"team_slug", "base_url", "api_token"} {
		t.Run(attr, func(t *testing.T) {
			p := New("test")()
			req := configureRequest(t, p, map[string]tftypes.Value{
				attr: tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			})
			resp := &provider.ConfigureResponse{}
			p.Configure(context.Background(), req, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatalf("expected an error for unknown %s", attr)
			}
			for _, d := range resp.Diagnostics.Errors() {
				if d.Summary() != "Unknown Auth0 Teams Provider Value" {
					t.Errorf("unexpected error summary %q: %s", d.Summary(), d.Detail())
				}
			}
		})
	}
}

func TestProviderConfigure_fromEnvironment(t *testing.T) {
	t.Setenv("AUTH0_TEAMS_TEAM_SLUG", "env-team")
	t.Setenv("AUTH0_TEAMS_API_TOKEN", "env-token")

	p := New("test")()
	resp := &provider.ConfigureResponse{}
	p.Configure(context.Background(), configureRequest(t, p, nil), resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics.Errors())
	}
	if resp.ResourceData == nil || resp.DataSourceData == nil || resp.ListResourceData == nil {
		t.Errorf("expected the client to be passed to resources, data sources, and list resources")
	}
}
