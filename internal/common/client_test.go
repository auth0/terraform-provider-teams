package common

import (
	"net/http"
	"testing"
	"time"
)

func TestNewTeamsClient_StaticToken(t *testing.T) {
	t.Run("team_slug is required", func(t *testing.T) {
		c, err := NewTeamsClient(Config{TeamSlug: "my-team", APIToken: "tok"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if c == nil {
			t.Fatal("expected a client")
		}
	})

	t.Run("base_url overrides but does not replace team_slug", func(t *testing.T) {
		c, err := NewTeamsClient(Config{TeamSlug: "my-team", BaseURL: "https://custom.example.com", APIToken: "tok"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if c == nil {
			t.Fatal("expected a client")
		}
	})

	t.Run("missing team_slug errors even with base_url", func(t *testing.T) {
		_, err := NewTeamsClient(Config{BaseURL: "https://my-team.teams.auth0.com", APIToken: "tok"})
		if err == nil {
			t.Fatal("expected an error when team_slug is missing")
		}
	})

	t.Run("debug enabled still builds", func(t *testing.T) {
		c, err := NewTeamsClient(Config{TeamSlug: "my-team", APIToken: "tok", Debug: true})
		if err != nil || c == nil {
			t.Fatalf("expected a client with debug enabled, err=%v", err)
		}
	})
}

// TODO(post-EA): re-enable M2M (client credentials) auth
// func TestNewTeamsClient_ClientCredentials(t *testing.T) {
// 	t.Run("requires team_slug", func(t *testing.T) {
// 		_, err := NewTeamsClient(Config{ClientID: "id", ClientSecret: "secret", TenantDomain: "t.us.auth0.com"})
// 		if err == nil {
// 			t.Fatal("expected an error when team_slug is missing")
// 		}
// 	})
//
// 	t.Run("requires tenant_domain", func(t *testing.T) {
// 		_, err := NewTeamsClient(Config{ClientID: "id", ClientSecret: "secret", TeamSlug: "my-team"})
// 		if err == nil {
// 			t.Fatal("expected an error when tenant_domain is missing")
// 		}
// 	})
//
// 	t.Run("valid client credentials", func(t *testing.T) {
// 		c, err := NewTeamsClient(Config{
// 			ClientID:     "id",
// 			ClientSecret: "secret",
// 			TeamSlug:     "my-team",
// 			TenantDomain: "t.us.auth0.com",
// 		})
// 		if err != nil {
// 			t.Fatalf("unexpected error: %v", err)
// 		}
// 		if c == nil {
// 			t.Fatal("expected a client")
// 		}
// 	})
//
// 	t.Run("debug enabled still builds", func(t *testing.T) {
// 		c, err := NewTeamsClient(Config{
// 			ClientID:     "id",
// 			ClientSecret: "secret",
// 			TeamSlug:     "my-team",
// 			TenantDomain: "t.us.auth0.com",
// 			Debug:        true,
// 		})
// 		if err != nil || c == nil {
// 			t.Fatalf("expected a client with debug enabled, err=%v", err)
// 		}
// 	})
//
// 	t.Run("with audience and base_url", func(t *testing.T) {
// 		c, err := NewTeamsClient(Config{
// 			ClientID:     "id",
// 			ClientSecret: "secret",
// 			TeamSlug:     "my-team",
// 			TenantDomain: "t.us.auth0.com",
// 			Audience:     "https://my-team.teams.auth0.com/api",
// 			BaseURL:      "https://my-team.teams.auth0.com",
// 		})
// 		if err != nil {
// 			t.Fatalf("unexpected error: %v", err)
// 		}
// 		if c == nil {
// 			t.Fatal("expected a client")
// 		}
// 	})
// }

func TestAppendHTTPClient(t *testing.T) {
	t.Run("explicit client wins", func(t *testing.T) {
		opts := appendHTTPClient(nil, Config{HTTPClient: &http.Client{}})
		if len(opts) != 1 {
			t.Errorf("expected one option for explicit HTTP client, got %d", len(opts))
		}
	})

	t.Run("timeout adds an option", func(t *testing.T) {
		opts := appendHTTPClient(nil, Config{Timeout: 5 * time.Second})
		if len(opts) != 1 {
			t.Errorf("expected one option for timeout, got %d", len(opts))
		}
	})

	t.Run("nothing set adds nothing", func(t *testing.T) {
		// Guard against the package-level TestHTTPClient being set elsewhere.
		saved := TestHTTPClient
		TestHTTPClient = nil
		defer func() { TestHTTPClient = saved }()

		opts := appendHTTPClient(nil, Config{})
		if len(opts) != 0 {
			t.Errorf("expected no options, got %d", len(opts))
		}
	})
}
