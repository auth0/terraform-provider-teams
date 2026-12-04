# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Features

- `teams_tenant` resource to create, read, delete, and import public cloud tenants (set `locality`) and private cloud tenants (set `environment`). The Teams API has no update operation, so every configurable attribute is immutable, and a change is rejected at plan time instead of destroying the tenant.
- `admin_email` on `teams_tenant` is a write-only attribute. It is sent once when the tenant is created and is never stored in the plan or state. This requires Terraform or OpenTofu 1.11 or later.
- `teams_tenant` supports resource identity, so it can be imported with an `import` block that uses `identity`, as well as with an ID.
- `teams_tenant` and `teams_tenants` data sources to look up one tenant or list all tenants in the team.
- Authentication with a static `api_token`, configured on the provider or through `AUTH0_TEAMS_API_TOKEN`. The provider also reads `team_slug`, `base_url`, and `debug` from `AUTH0_TEAMS_*` environment variables.
- `teams_tenant` supports `timeouts` for `create` and `delete`. Both default to 10 minutes.
- `teams_tenant` list resource for `terraform query`, which discovers existing tenants and can generate import configuration. Filter by `environment`, `environment_tag`, `locality`, and `sort`. This requires Terraform 1.14 or later, because OpenTofu does not support `query` yet.
