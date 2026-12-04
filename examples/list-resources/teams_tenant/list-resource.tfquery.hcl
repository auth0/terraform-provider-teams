# Requires Terraform 1.14 or later. Run `terraform query` to discover existing
# tenants, then use `terraform query -generate-config-out=tenants.tf` to
# generate resource and import blocks for them.
list "teams_tenant" "all" {
  provider = teams

  config {
    # Optional filters.
    # locality        = "us"
    # environment_tag = "production"
  }
}
