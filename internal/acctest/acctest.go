package acctest

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/auth0/terraform-provider-teams/internal/common"
	"github.com/auth0/terraform-provider-teams/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/cassette"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/recorder"
)

var (
	emailPattern        = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	domainPattern       = regexp.MustCompile(`[a-zA-Z0-9\-]+(\.[a-zA-Z0-9\-]+)*\.auth0(app)?\.com`)
	clientIDPattern     = regexp.MustCompile(`"client_id"\s*:\s*"([^"]+)"`)
	clientSecretPattern = regexp.MustCompile(`"client_secret"\s*:\s*"([^"]+)"`)
	// memberIDBodyPattern matches member IDs in JSON response bodies, where they
	// appear as "id" or "member_id" connection-prefixed identifiers such as
	// "google-oauth2|123" or "samlp|okta|user@example.com". The pipe character
	// distinguishes them from tenant IDs (UUIDs), so only member IDs are
	// redacted. The email-bearing variants are also caught by emailPattern, but
	// this covers the connection-only forms too.
	memberIDBodyPattern = regexp.MustCompile(`"(id|member_id)"\s*:\s*"[a-zA-Z0-9\-]+\|[^"]+"`)
	// memberPathPattern matches the member ID segment in any member URL, both
	// the bare member GET (/api/members/{id}) and the member-tenants endpoints
	// (/api/members/{id}/tenants[/{environment}]). Member IDs are external user
	// identifiers (e.g. google-oauth2|1234567890 or samlp|okta|user@example.com),
	// so the ID is redacted out of the saved cassette URL and normalized in the
	// request matcher so replay matches regardless of which member ID the test
	// was recorded with. Only the ID segment is replaced; any /tenants/{env}
	// suffix is preserved because it is part of the match key.
	memberPathPattern = regexp.MustCompile(`/members/[^/?]+`)
	// tenantNamePattern matches the randomized tenant names tests generate while
	// recording (tf-acc-test-<suffix>-<randomint>) so the random integer suffix
	// can be normalized away. The Auth0 Teams API forbids reusing a tenant name
	// even after deletion, so recording must use a fresh random name; stripping
	// the suffix here lets the saved cassette match the stable name replay uses.
	tenantNamePattern = regexp.MustCompile(`(tf-acc-test-[a-z]+)-\d+`)
)

func ProtoV6ProviderFactories() map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"teams": providerserver.NewProtocol6WithError(provider.New("test")()),
	}
}

func SkipUnlessLive(t *testing.T) {
	t.Helper()
	if os.Getenv("LIVE") == "" {
		t.Skip("Skipping e2e-only test; set LIVE=1 to run")
	}
}

// SetupValidationOnly prepares the environment for acceptance tests that fail
// before any API call is made (schema validators, create-time required-field
// checks, immutability guards). It enables the acceptance harness and supplies
// dummy provider credentials so the provider can configure, but installs no VCR
// recorder, so these tests need no recorded cassette. Use it for any test whose
// every step is expected to error at plan or early apply.
func SetupValidationOnly(t *testing.T) {
	t.Helper()
	enableAcc(t)
	setDummyCredentials(t)
}

func SetupVCR(t *testing.T, cassetteName string) {
	t.Helper()

	enableAcc(t)

	// Live mode: skip VCR entirely, use real HTTP client and credentials.
	if os.Getenv("LIVE") != "" {
		return
	}

	rec := NewRecorder(t, cassetteName)
	common.TestHTTPClient = rec.GetDefaultClient()

	if os.Getenv("RECORD") == "" {
		setDummyCredentials(t)
	}

	t.Cleanup(func() {
		common.TestHTTPClient = nil
	})
}

// enableAcc opts the test into the terraform-plugin-testing acceptance harness,
// which otherwise skips the test unless TF_ACC is set.
func enableAcc(t *testing.T) {
	t.Helper()
	t.Setenv("TF_ACC", "1")
}

// setDummyCredentials supplies the minimum provider configuration so the
// provider can build its client against the replay/no-op transport without
// reaching out for real credentials.
func setDummyCredentials(t *testing.T) {
	t.Helper()
	t.Setenv("AUTH0_TEAMS_TEAM_SLUG", "test-team")
	t.Setenv("AUTH0_TEAMS_BASE_URL", "https://test.teams.auth0.com")
	t.Setenv("AUTH0_TEAMS_API_TOKEN", "test-token")
}

func NewRecorder(t *testing.T, cassetteName string) *recorder.Recorder {
	t.Helper()

	cassettePath := filepath.Join(rootDir(), "testdata", "recordings", cassetteName)

	mode := recorder.ModeReplayOnly
	if os.Getenv("RECORD") != "" {
		mode = recorder.ModeRecordOnly
	}

	rec, err := recorder.New(cassettePath,
		recorder.WithMode(mode),
		recorder.WithHook(redactSensitiveData, recorder.BeforeSaveHook),
		recorder.WithMatcher(matchRequest),
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := rec.Stop(); err != nil {
			t.Fatal(err)
		}
	})

	return rec
}

func RecorderHTTPClient(rec *recorder.Recorder) *http.Client {
	return rec.GetDefaultClient()
}

func rootDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "..")
}

func redactSensitiveData(i *cassette.Interaction) error {
	for key := range i.Request.Headers {
		lower := strings.ToLower(key)
		if lower == "authorization" || lower == "cookie" || lower == "x-api-key" {
			i.Request.Headers[key] = []string{"REDACTED"}
		}
	}

	i.Request.Body = redactRequestBody(i.Request.Body)
	i.Response.Body = redactBody(i.Response.Body)

	if host := i.Request.Headers.Get("Host"); host != "" {
		i.Request.Headers.Set("Host", "REDACTED.teams.auth0.com")
	}

	i.Request.Host = "REDACTED.teams.auth0.com"
	i.Request.URL = redactHost(i.Request.URL)

	return nil
}

func redactRequestBody(body string) string {
	body = emailPattern.ReplaceAllString(body, "redacted@example.com")
	body = normalizeTenantName(body)
	return body
}

func redactBody(body string) string {
	body = memberIDBodyPattern.ReplaceAllString(body, `"$1":"auth0|REDACTED_MEMBER"`)
	body = emailPattern.ReplaceAllString(body, "redacted@example.com")
	body = domainPattern.ReplaceAllString(body, "redacted-tenant.test.auth0.com")
	body = clientIDPattern.ReplaceAllString(body, `"client_id":"REDACTED_CLIENT_ID"`)
	body = clientSecretPattern.ReplaceAllString(body, `"client_secret":"REDACTED_CLIENT_SECRET"`)
	body = normalizeTenantName(body)
	return body
}

// normalizeTenantName strips the random integer suffix from generated tenant
// names so a cassette recorded with tf-acc-test-full-1234567890 replays against
// the stable tf-acc-test-full name the test uses in replay mode.
func normalizeTenantName(body string) string {
	return tenantNamePattern.ReplaceAllString(body, "$1")
}

func redactHost(rawURL string) string {
	if scheme, rest, ok := strings.Cut(rawURL, "://"); ok {
		if _, path, ok := strings.Cut(rest, "/"); ok {
			rawURL = scheme + "://REDACTED.teams.auth0.com/" + path
		}
	}
	// Strip the member ID from member URLs so external user identifiers do not
	// land in the saved cassette. Any /tenants/{env} suffix is preserved.
	return memberPathPattern.ReplaceAllString(rawURL, "/members/REDACTED_MEMBER")
}

func matchRequest(r *http.Request, cr cassette.Request) bool {
	if r.Method != cr.Method {
		return false
	}

	reqPath := r.URL.Path
	crPath := extractPath(cr.URL)

	reqNorm := normalizePath(reqPath)
	crNorm := normalizePath(crPath)

	return reqNorm == crNorm
}

// normalizePath canonicalizes a request path so replay matches the recorded
// interaction. Only the member ID segment of member URLs is normalized, because
// the member ID used at replay differs from the one recorded. Tenant UUIDs are
// deliberately NOT normalized: they are real IDs from the recorded create
// responses and are stored in state, so matching on the exact UUID makes each
// per-tenant GET resolve to its own interaction. Normalizing them would collapse
// distinct tenant GETs into one signature and let go-vcr hand back the wrong
// tenant's response when resources are created or refreshed concurrently.
func normalizePath(path string) string {
	return memberPathPattern.ReplaceAllString(path, "/members/REDACTED_MEMBER")
}

func extractPath(rawURL string) string {
	if _, rest, ok := strings.Cut(rawURL, "://"); ok {
		if _, afterHost, ok := strings.Cut(rest, "/"); ok {
			path, _, _ := strings.Cut("/"+afterHost, "?")
			return path
		}
	}
	return rawURL
}
