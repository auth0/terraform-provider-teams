![Auth0 Teams Terraform Provider](https://cdn.auth0.com/website/cdts/banners/terraform-provider-teams-banner.png)

<div align="center">
  <h1>Auth0 Teams Terraform Provider</h1>

[![Go Report Card](https://goreportcard.com/badge/github.com/auth0/terraform-provider-teams?style=flat-square)](https://goreportcard.com/report/github.com/auth0/terraform-provider-teams)
[![Release](https://img.shields.io/github/v/release/auth0/terraform-provider-teams?logo=terraform&include_prereleases&style=flat-square)](https://github.com/auth0/terraform-provider-teams/releases)
[![License](https://img.shields.io/github/license/auth0/terraform-provider-teams.svg?logo=fossa&style=flat-square)](https://github.com/auth0/terraform-provider-teams/blob/main/LICENSE)
[![Build Status](https://img.shields.io/github/actions/workflow/status/auth0/terraform-provider-teams/test.yml?branch=main)](https://github.com/auth0/terraform-provider-teams/actions?query=branch%3Amain)

</div>

-------------------------------------

The Auth0 Teams Terraform Provider is the official plugin for managing Auth0 Teams organization configuration through
[Terraform](https://www.terraform.io/) and [OpenTofu](https://opentofu.org/). It enables infrastructure-as-code
management of tenants, with data sources for reading a single tenant or listing the tenants in your team, and a list
resource that discovers existing tenants so you can import them in bulk with Terraform 1.14 or later.

:book: [Documentation](#documentation) | :rocket: [Getting Started](#getting-started) | :speech_balloon: [Feedback](#feedback)

-------------------------------------

## Documentation

- [Terraform Registry Docs](https://registry.terraform.io/providers/auth0/teams/latest/docs)
- [Contributing Guide](./CONTRIBUTING.md)

## Getting Started

### Requirements

- [Terraform](https://www.terraform.io/downloads) >= 1.11 or [OpenTofu](https://opentofu.org/) >= 1.11. The
  `admin_email` write-only attribute needs it.
- To discover existing tenants with `terraform query`, Terraform >= 1.14. OpenTofu does not support `query` or list
  resources yet.
- An [Auth0 Teams](https://auth0.com) account with API access

### Installation

Terraform uses the [Terraform Registry](https://registry.terraform.io/) to download and install providers. To install
this provider, copy and paste the following code into your Terraform configuration. Then, run `terraform init`.

```terraform
terraform {
  required_providers {
    teams = {
      source  = "auth0/teams"
      version = "1.0.0-beta.0"
    }
  }
}

provider "teams" {
  team_slug = "my-team"      # or set AUTH0_TEAMS_TEAM_SLUG
  api_token = var.api_token  # or set AUTH0_TEAMS_API_TOKEN
}
```

```shell
$ terraform init
```

### Authentication

During the Limited EA the provider authenticates with a static API token only.
Set `api_token` and `team_slug`. Every setting can also be supplied through the
matching `AUTH0_TEAMS_*` environment variable (for example `AUTH0_TEAMS_API_TOKEN`
and `AUTH0_TEAMS_TEAM_SLUG`).

`team_slug` is required; `base_url` is an optional override of the derived API
endpoint, not a replacement for `team_slug`.

Set `debug = true` (or `AUTH0_TEAMS_DEBUG=true`) to log API requests and
responses for troubleshooting. Credential headers are redacted, and the output
is only shown when Terraform provider logging is enabled, so run with
`TF_LOG_PROVIDER=DEBUG`.

### Example Usage

```terraform
# Create a public cloud tenant. admin_email is write-only: it is sent once when
# the tenant is created and is never stored in state.
resource "teams_tenant" "dev" {
  admin_email     = "admin@company.com"
  locality        = "us"
  tenant_name     = "dev-tenant"
  environment_tag = "development"
}

# Create a private cloud tenant. Set environment instead of locality.
resource "teams_tenant" "private" {
  admin_email = "admin@company.com"
  environment = "my-private-cloud"
  tenant_name = "private-tenant"
}

# Read a single tenant by ID.
data "teams_tenant" "dev" {
  id = teams_tenant.dev.id
}

# List the tenants in the team.
data "teams_tenants" "all" {}

output "dev_domain" {
  value = data.teams_tenant.dev.domain
}

output "tenant_ids" {
  value = [for t in data.teams_tenants.all.tenants : t.tenant_id]
}
```

### Importing existing tenants

The API has no update operation, so every `teams_tenant` attribute is immutable, and changing one is rejected at plan
time instead of destroying the tenant. To bring tenants you already have under Terraform, run `terraform query` against
the `teams_tenant` list resource. It writes the resource and `import` blocks for you. See the
[bulk import guide](https://registry.terraform.io/providers/auth0/teams/latest/docs/guides/bulk-import-tenants).

For the full list of resources, data sources, and configuration options, see the
[provider documentation on the Terraform Registry](https://registry.terraform.io/providers/auth0/teams/latest/docs).

## Feedback

### Contributing

We appreciate feedback and contribution to this repo! Before you get started, please see the following:

- [Auth0's general contribution guidelines](https://github.com/auth0/open-source-template/blob/master/GENERAL-CONTRIBUTING.md)
- [Auth0's code of conduct guidelines](https://github.com/auth0/open-source-template/blob/master/CODE-OF-CONDUCT.md)
- [This repo's contribution guide](./CONTRIBUTING.md)

### Raise an issue

To provide feedback or report a bug, [please raise an issue on our issue tracker](https://github.com/auth0/terraform-provider-teams/issues).

### Vulnerability reporting

Please do not report security vulnerabilities on the public GitHub issue tracker. The
[Responsible Disclosure Program](https://auth0.com/responsible-disclosure-policy) details the procedure for disclosing security issues.

---

<div align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="https://cdn.auth0.com/website/sdks/logos/auth0_light_mode.png" width="150">
    <source media="(prefers-color-scheme: dark)" srcset="https://cdn.auth0.com/website/sdks/logos/auth0_dark_mode.png" width="150">
    <img alt="Auth0 Logo" src="https://cdn.auth0.com/website/sdks/logos/auth0_light_mode.png" width="150">
  </picture>
</div>

<div align="center">

Auth0 is an easy to implement, adaptable authentication and authorization platform.
To learn more checkout [Why Auth0?](https://auth0.com/why-auth0)

This project is licensed under the MPL-2.0 license. See the [LICENSE](LICENSE) file for more info.

</div>
