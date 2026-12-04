package tenant_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/auth0/terraform-provider-teams/internal/acctest"
	sdkacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// tenantName returns the tenant name to use for a test that sets one
// explicitly. The Auth0 Teams API rejects duplicate tenant names with 409 and
// the name cannot be reused even after deletion, so any run that hits the real
// API (record or live) must use a fresh random name. Pure replay, by contrast,
// must use a stable name that matches the recorded cassette response.
//
// To bridge the two, recording uses a random name and the cassette save hook
// (normalizeTenantName in acctest) strips the random suffix back to the stable
// "tf-acc-test-<suffix>" token. Replay then uses that same stable token.
//
// Recording note: the admin_email in the configs below is a placeholder
// (admin@example.com). To record against the live API (RECORD=1), set it to a
// real team member's email first. Emails are redacted to redacted@example.com in
// the saved cassette and the request matcher ignores the body, so restore the
// placeholder before committing; replay does not depend on the real address.
func tenantName(suffix string) string {
	stable := "tf-acc-test-" + suffix
	if os.Getenv("LIVE") != "" || os.Getenv("RECORD") != "" {
		return sdkacctest.RandomWithPrefix(stable)
	}
	return stable
}

const testAccTenantBasic = `
resource "teams_tenant" "test" {
  admin_email     = "admin@example.com"
  locality        = "sus"
  environment_tag = "development"
}
`

func testAccTenantFull(name string) string {
	return fmt.Sprintf(`
resource "teams_tenant" "test" {
  admin_email     = "admin@example.com"
  locality        = "sus"
  tenant_name     = %[1]q
  environment_tag = "staging"
}
`, name)
}

const testAccTenantImport = `
resource "teams_tenant" "test" {
  admin_email     = "admin@example.com"
  locality        = "sus"
  environment_tag = "development"
}
`

func testAccTenantPrivate(name string) string {
	return fmt.Sprintf(`
resource "teams_tenant" "test" {
  admin_email = "admin@example.com"
  tenant_name = %[1]q
  environment = "stage-space-aws-0227"
}
`, name)
}

const testAccTenantMissingAdminEmail = `
resource "teams_tenant" "test" {
  locality        = "sus"
  environment_tag = "development"
}
`

const testAccTenantInvalidAdminEmail = `
resource "teams_tenant" "test" {
  admin_email     = "not-an-email"
  locality        = "sus"
  environment_tag = "development"
}
`

func TestAccTenant_basic(t *testing.T) {
	acctest.SetupVCR(t, "tenant_basic")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccTenantBasic,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("teams_tenant.test", "id"),
					// admin_email is write-only, so it must never reach state.
					resource.TestCheckNoResourceAttr("teams_tenant.test", "admin_email"),
					resource.TestCheckResourceAttr("teams_tenant.test", "locality", "sus"),
					resource.TestCheckResourceAttr("teams_tenant.test", "environment_tag", "development"),
					resource.TestCheckResourceAttrSet("teams_tenant.test", "domain"),
					resource.TestCheckResourceAttrSet("teams_tenant.test", "environment"),
					resource.TestCheckResourceAttrSet("teams_tenant.test", "created_at"),
				),
			},
			{
				ResourceName:      "teams_tenant.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccTenant_private(t *testing.T) {
	acctest.SetupVCR(t, "tenant_private")

	name := tenantName("private")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccTenantPrivate(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("teams_tenant.test", "id"),
					resource.TestCheckResourceAttr("teams_tenant.test", "tenant_name", name),
					resource.TestCheckResourceAttr("teams_tenant.test", "environment", "stage-space-aws-0227"),
					resource.TestCheckResourceAttrSet("teams_tenant.test", "domain"),
					resource.TestCheckResourceAttrSet("teams_tenant.test", "created_at"),
				),
			},
		},
	})
}

func TestAccTenant_full(t *testing.T) {
	acctest.SetupVCR(t, "tenant_full")

	name := tenantName("full")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccTenantFull(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("teams_tenant.test", "id"),
					resource.TestCheckResourceAttr("teams_tenant.test", "tenant_name", name),
					resource.TestCheckResourceAttr("teams_tenant.test", "locality", "sus"),
					resource.TestCheckResourceAttr("teams_tenant.test", "environment_tag", "staging"),
				),
			},
		},
	})
}

// admin_email is optional in the schema so a tenant can be imported and deleted
// without it, but the create path requires it. The check runs in Create before
// any API call, so no recorded interactions are needed.
func TestAccTenant_missingAdminEmail(t *testing.T) {
	acctest.SetupValidationOnly(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      testAccTenantMissingAdminEmail,
				ExpectError: regexp.MustCompile(`admin_email is required when creating a tenant`),
			},
		},
	})
}

// A malformed admin_email is rejected by the schema validator at plan time,
// before any API call.
func TestAccTenant_invalidAdminEmail(t *testing.T) {
	acctest.SetupValidationOnly(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      testAccTenantInvalidAdminEmail,
				ExpectError: regexp.MustCompile(`must be a valid email address`),
			},
		},
	})
}

func TestAccTenant_import(t *testing.T) {
	acctest.SetupVCR(t, "tenant_import")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccTenantImport,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("teams_tenant.test", "id"),
					resource.TestCheckResourceAttr("teams_tenant.test", "locality", "sus"),
				),
			},
			{
				ResourceName:      "teams_tenant.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// A tenant is either public cloud (locality) or private cloud (environment).
// Setting both, or neither, is rejected at plan time before any API call.
func TestAccTenant_localityAndEnvironmentValidation(t *testing.T) {
	acctest.SetupValidationOnly(t)

	tests := map[string]struct {
		config string
		errRe  *regexp.Regexp
	}{
		"both": {
			config: `
resource "teams_tenant" "test" {
  admin_email = "admin@example.com"
  locality    = "sus"
  environment = "stage-space-aws-0227"
}
`,
			errRe: regexp.MustCompile(`(?s)Invalid Attribute Combination.*Exactly one of`),
		},
		"neither": {
			config: `
resource "teams_tenant" "test" {
  admin_email = "admin@example.com"
}
`,
			errRe: regexp.MustCompile(`(?s)Missing Attribute Configuration.*Exactly one of`),
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories(),
				Steps: []resource.TestStep{
					{
						Config:      tc.config,
						ExpectError: tc.errRe,
					},
				},
			})
		})
	}
}

// environment_tag applies to public cloud tenants only.
func TestAccTenant_environmentTagConflictsWithEnvironment(t *testing.T) {
	acctest.SetupValidationOnly(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
resource "teams_tenant" "test" {
  admin_email     = "admin@example.com"
  environment     = "stage-space-aws-0227"
  environment_tag = "development"
}
`,
				ExpectError: regexp.MustCompile(`(?s)Invalid Attribute Combination.*environment_tag`),
			},
		},
	})
}
