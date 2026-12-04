package common

import (
	// TODO(post-EA): re-enable M2M (client credentials) auth
	// "context"
	"fmt"
	"net/http"
	"time"

	"github.com/auth0/teams-go/client"
	"github.com/auth0/teams-go/option"
)

// TestHTTPClient can be set by tests to inject a custom HTTP client (e.g. VCR recorder).
var TestHTTPClient *http.Client

type Config struct {
	TeamSlug string
	BaseURL  string
	Timeout  time.Duration
	APIToken string
	// TODO(post-EA): re-enable M2M (client credentials) auth
	// TenantDomain string
	// ClientID     string
	// ClientSecret string
	// Audience     string
	HTTPClient *http.Client
	// Debug enables the SDK's request/response logging (credential headers are
	// redacted by the SDK). Output goes to the standard logger.
	Debug bool
}

func NewTeamsClient(cfg Config) (*client.Teams, error) {
	// TODO(post-EA): re-enable M2M (client credentials) auth
	// if cfg.ClientID != "" || cfg.ClientSecret != "" {
	// 	return newClientCredentialsClient(cfg)
	// }
	return newStaticTokenClient(cfg)
}

func newStaticTokenClient(cfg Config) (*client.Teams, error) {
	if cfg.TeamSlug == "" {
		return nil, fmt.Errorf("team_slug is required")
	}

	opts := []option.RequestOption{}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	if cfg.APIToken != "" {
		opts = append(opts, option.WithToken(cfg.APIToken))
	}
	if cfg.Debug {
		opts = append(opts, option.WithDebug(true))
	}
	opts = appendHTTPClient(opts, cfg)

	// Always route through client.New so the SDK installs its debug/telemetry
	// transport chain regardless of auth mode. A static token needs no
	// tenant_domain; base_url is an optional override of the slug-derived URL.
	return client.New(cfg.TeamSlug, opts...)
}

// TODO(post-EA): re-enable M2M (client credentials) auth
// func newClientCredentialsClient(cfg Config) (*client.Teams, error) {
// 	if cfg.TeamSlug == "" {
// 		return nil, fmt.Errorf("team_slug is required")
// 	}
// 	if cfg.TenantDomain == "" {
// 		return nil, fmt.Errorf("tenant_domain is required when using client credentials")
// 	}
//
// 	// context.Background() is deliberate: the SDK uses this context for the
// 	// long-lived OAuth2 token source, which refreshes tokens for the lifetime
// 	// of the client (the whole Terraform run). A request-scoped context would
// 	// be cancelled after provider Configure returns, breaking later refreshes.
// 	ctx := context.Background()
//
// 	// tenant_domain now travels inside the client-credentials option.
// 	var authOpt option.RequestOption
// 	if cfg.Audience != "" {
// 		authOpt = option.WithClientCredentialsAndAudience(ctx, cfg.TenantDomain, cfg.ClientID, cfg.ClientSecret, cfg.Audience)
// 	} else {
// 		authOpt = option.WithClientCredentials(ctx, cfg.TenantDomain, cfg.ClientID, cfg.ClientSecret)
// 	}
//
// 	opts := []option.RequestOption{authOpt}
// 	if cfg.BaseURL != "" {
// 		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
// 	}
// 	if cfg.Debug {
// 		opts = append(opts, option.WithDebug(true))
// 	}
// 	opts = appendHTTPClient(opts, cfg)
//
// 	return client.New(cfg.TeamSlug, opts...)
// }

func appendHTTPClient(opts []option.RequestOption, cfg Config) []option.RequestOption {
	switch {
	case cfg.HTTPClient != nil:
		opts = append(opts, option.WithHTTPClient(cfg.HTTPClient))
	case TestHTTPClient != nil:
		opts = append(opts, option.WithHTTPClient(TestHTTPClient))
	case cfg.Timeout > 0:
		opts = append(opts, option.WithHTTPClient(&http.Client{Timeout: cfg.Timeout}))
	}
	return opts
}
