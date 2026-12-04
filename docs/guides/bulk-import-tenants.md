---
page_title: "Bulk importing existing tenants - teams"
subcategory: ""
description: |-
  Bring every existing Auth0 Teams tenant under Terraform management in one pass,
  with no manual per-tenant editing.
---

# Bulk importing existing tenants

If you already have tenants created through the dashboard or API, you can bring
all of them under Terraform management at once. The provider includes a list
resource for `teams_tenant`, so `terraform query` can discover your tenants and
write both the resource blocks and the `import` blocks for you.

## Requirements

Terraform 1.14 or later. The `terraform query` command and list resources were
introduced in that release. OpenTofu does not support them yet, so with OpenTofu
use the [manual steps](#doing-it-manually-for-a-few-tenants) below.

## Steps

### 1. Authenticate

Configure the provider the same way you would for any other run, either in a
`provider "teams"` block or with environment variables.

```shell
export AUTH0_TEAMS_TEAM_SLUG="<your-team>"
export AUTH0_TEAMS_API_TOKEN="<token with read:tenants>"
```

### 2. Describe what to list

Create a file ending in `.tfquery.hcl` next to your configuration. It needs the
provider declared in your `required_providers` block, and a `list` block for the
tenants you want.

```terraform
list "teams_tenant" "all" {
  provider = teams
}
```

To import only some tenants, add a `config` block with any of `environment`,
`environment_tag`, `locality`, or `sort`.

```terraform
list "teams_tenant" "production" {
  provider = teams

  config {
    environment_tag = "production"
  }
}
```

### 3. Generate the configuration

```shell
terraform query -generate-config-out=tenants.tf
```

Terraform prints the tenants it found and writes `tenants.tf`. For each tenant
the file holds one `teams_tenant` resource block and one matching `import`
block. The list resource keeps `locality` and `environment_tag` for a public
cloud tenant and `environment` for a private cloud tenant, so the generated
blocks pass validation as they are.

### 4. Review the generated file

The generated blocks set `admin_email = null` and `timeouts = null`. You can
delete both lines. `admin_email` is write-only and is only needed to create a
tenant, so an imported tenant does not need it.

Move the resource blocks into your main configuration and give them names that
make sense for your team.

### 5. Plan and apply

```shell
terraform plan
# Expect: "N to import, 0 to add, 0 to change, 0 to destroy"

terraform apply
```

After apply, `terraform plan` should report no changes.

### 6. Remove the import blocks (optional)

`import` blocks are one-time instructions. Once the import has been applied, you
can delete them. The resource blocks are what Terraform manages going forward.

## Safety

Import never creates or deletes a tenant, so a bulk import cannot damage existing
infrastructure or hit the API's daily create and delete limits. If a block ever
has the wrong value for an attribute, the import still does no harm. Every tenant
attribute is immutable, so the next plan fails with an "Attribute Is Immutable"
error rather than recreating or deleting the tenant. Fix the block and run the
plan again.

## Doing it manually for a few tenants

For a small number of tenants, on a Terraform version older than 1.14, or with
OpenTofu, list the tenant IDs with the `teams_tenants` data source, write one
`import` block per tenant, and a matching resource block that sets `locality`
(public) or `environment` (private). See the `teams_tenant` resource import
documentation for details.
