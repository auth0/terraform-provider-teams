# List all tenants in the team.
data "teams_tenants" "all" {}

# Optionally cap the number of results fetched across pages.
data "teams_tenants" "first_ten" {
  max_results = 10
}

# Filter server-side. Public-cloud tenants can be narrowed by environment_tag
# and locality; private-cloud tenants by environment.
data "teams_tenants" "production_us" {
  environment_tag = "production"
  locality        = "us"
  sort            = "created_at:-1"
}

output "tenant_ids" {
  value = [for t in data.teams_tenants.all.tenants : t.tenant_id]
}

output "tenant_domains" {
  value = [for t in data.teams_tenants.all.tenants : t.domain]
}
