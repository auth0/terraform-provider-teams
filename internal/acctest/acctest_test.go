package acctest

import "testing"

func TestRedactHost(t *testing.T) {
	tests := map[string]struct {
		in   string
		want string
	}{
		"host and path": {
			in:   "https://acme.teams.auth0.com/api/tenants?take=3",
			want: "https://REDACTED.teams.auth0.com/api/tenants?take=3",
		},
		"member id": {
			in:   "https://acme.teams.auth0.com/api/members/google-oauth2|123/tenants",
			want: "https://REDACTED.teams.auth0.com/api/members/REDACTED_MEMBER/tenants",
		},
		"no path is unchanged": {
			in:   "https://acme.teams.auth0.com",
			want: "https://acme.teams.auth0.com",
		},
		"no scheme is unchanged": {
			in:   "/api/tenants",
			want: "/api/tenants",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := redactHost(tc.in); got != tc.want {
				t.Errorf("redactHost(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestExtractPath(t *testing.T) {
	tests := map[string]struct {
		in   string
		want string
	}{
		"path and query": {"https://acme.teams.auth0.com/api/tenants?take=3", "/api/tenants"},
		"path only":      {"https://acme.teams.auth0.com/api/tenants/abc", "/api/tenants/abc"},
		"host only":      {"https://acme.teams.auth0.com", "https://acme.teams.auth0.com"},
		"no scheme":      {"/api/tenants?x=1", "/api/tenants?x=1"},
		"root path":      {"https://acme.teams.auth0.com/", "/"},
		"query on root":  {"https://acme.teams.auth0.com/?a=b", "/"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := extractPath(tc.in); got != tc.want {
				t.Errorf("extractPath(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
