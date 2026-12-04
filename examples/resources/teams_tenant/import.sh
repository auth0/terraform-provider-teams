# Import a tenant by its ID. Write a matching resource block first. Set locality
# for a public cloud tenant, or environment for a private cloud tenant.
#
#   resource "teams_tenant" "example" {
#     locality = "us"
#   }
terraform import teams_tenant.example TENANT_ID

# Terraform or OpenTofu 1.12 or later can also import with an import block that uses the
# tenant's identity.
#
#   import {
#     to = teams_tenant.example
#     identity = {
#       id = "TENANT_ID"
#     }
#   }
