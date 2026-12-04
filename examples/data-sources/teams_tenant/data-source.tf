data "teams_tenant" "example" {
  id = "tenant-id-here"
}

output "tenant_domain" {
  value = data.teams_tenant.example.domain
}

output "tenant_environment" {
  value = data.teams_tenant.example.environment
}
