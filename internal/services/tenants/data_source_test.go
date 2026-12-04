package tenants_test

import (
	"testing"

	"github.com/auth0/terraform-provider-teams/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Capped with max_results so the recorded cassette holds a small, bounded set
// of tenants rather than the team's entire tenant list.
const testAccTenantsDataSourceBasic = `
data "teams_tenants" "test" {
  max_results = 5
}
`

const testAccTenantsDataSourceWithMaxResults = `
data "teams_tenants" "test" {
  max_results = 1
}
`

func TestAccTenantsDataSource_basic(t *testing.T) {
	acctest.SetupVCR(t, "tenants_data_source_basic")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccTenantsDataSourceBasic,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.teams_tenants.test", "tenants.#"),
					resource.TestCheckResourceAttrSet("data.teams_tenants.test", "tenants.0.tenant_id"),
				),
			},
		},
	})
}

func TestAccTenantsDataSource_withMaxResults(t *testing.T) {
	acctest.SetupVCR(t, "tenants_data_source_max_results")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccTenantsDataSourceWithMaxResults,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.teams_tenants.test", "max_results", "1"),
					resource.TestCheckResourceAttr("data.teams_tenants.test", "tenants.#", "1"),
				),
			},
		},
	})
}
