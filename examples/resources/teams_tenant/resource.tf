# Every attribute is immutable after creation. Changing one is rejected at plan
# time instead of destroying the tenant.

# Public cloud tenant: set locality (and optionally environment_tag).
resource "teams_tenant" "public_example" {
  admin_email     = "admin@example.com"
  tenant_name     = "my-tenant"
  locality        = "us"
  environment_tag = "development"

  # Use this if the value is managed outside Terraform (for example edited in
  # the dashboard) and you do not want the plan to report it.
  # lifecycle {
  #   ignore_changes = [environment_tag]
  # }
}

# Private cloud tenant: set environment to the target private cloud environment.
resource "teams_tenant" "private_example" {
  admin_email = "admin@example.com"
  tenant_name = "my-private-tenant"
  environment = "test-aws-fancy-grizzly-260421"
}
