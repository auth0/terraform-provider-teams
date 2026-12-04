package tenant_test

import (
	"testing"

	"github.com/auth0/terraform-provider-teams/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// Lists existing tenants with `terraform query`. The cassette was recorded
// against the real API, so the checks only assert on the shape of the results,
// not on specific tenants.
func TestAccTenantList_basic(t *testing.T) {
	acctest.SetupVCR(t, "tenant_list_basic")

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Query: true,
				Config: `
provider "teams" {}

list "teams_tenant" "all" {
  provider         = teams
  limit            = 3
  include_resource = true
}
`,
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLengthAtLeast("teams_tenant.all", 1),
				},
			},
		},
	})
}
