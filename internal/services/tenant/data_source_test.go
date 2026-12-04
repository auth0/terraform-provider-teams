package tenant_test

import (
	"testing"

	"github.com/auth0/terraform-provider-teams/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Recording note: admin_email below is a placeholder (admin@example.com). To
// record against the live API (RECORD=1), set it to a real team member's email,
// then restore the placeholder before committing. Emails are redacted in the
// saved cassette and the request matcher ignores the body, so replay does not
// depend on the real address.
const testAccTenantDataSourceBasic = `
resource "teams_tenant" "test" {
  admin_email     = "admin@example.com"
  locality        = "sus"
  environment_tag = "development"
}

data "teams_tenant" "test" {
  id = teams_tenant.test.id
}
`

func TestAccTenantDataSource_basic(t *testing.T) {
	acctest.SetupVCR(t, "tenant_data_source_basic")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccTenantDataSourceBasic,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.teams_tenant.test", "id", "teams_tenant.test", "id"),
					resource.TestCheckResourceAttrPair("data.teams_tenant.test", "domain", "teams_tenant.test", "domain"),
					resource.TestCheckResourceAttrPair("data.teams_tenant.test", "environment", "teams_tenant.test", "environment"),
					resource.TestCheckResourceAttrPair("data.teams_tenant.test", "locality", "teams_tenant.test", "locality"),
					resource.TestCheckResourceAttrPair("data.teams_tenant.test", "created_at", "teams_tenant.test", "created_at"),
				),
			},
		},
	})
}
