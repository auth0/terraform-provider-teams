# Contributing to terraform-provider-teams

Thank you for your interest in contributing to the Auth0 Teams Terraform Provider.

## Prerequisites

- [Go](https://golang.org/doc/install) 1.25+ (see `go.mod`)
- [Terraform](https://www.terraform.io/downloads.html) 1.11+ (the acceptance tests use write-only attributes, and the `terraform query` test needs 1.14+ and is skipped on older versions)
- [golangci-lint](https://golangci-lint.run/welcome/install/) v2.15.0 (`make deps` installs the pinned version)

## Getting Started

1. Clone the repository:

```sh
git clone git@github.com:auth0/terraform-provider-teams.git
cd terraform-provider-teams
```

2. Install dependencies:

```sh
go mod download
make deps
```

3. Build the provider:

```sh
make build
```

4. Install locally for development:

```sh
make install
```

This places the binary in your local Terraform plugin directory so you can reference it in `.tf` files without publishing.

## Project Structure

```
internal/
├── provider/          # Provider configuration and registration
├── common/            # Shared utilities (client, errors, validators, schema helpers)
├── acctest/           # VCR test setup and helpers
└── services/
    └── tenant/        # teams_tenant resource + teams_tenant and teams_tenants data sources
```

Each service package follows this convention:

| File | Purpose |
|------|---------|
| `resource.go` | Resource CRUD implementation and schema |
| `list_resource.go` | List resource for `terraform query` (needs resource identity on the resource) |
| `data_source.go` | Data source implementation and schema |
| `model.go` | Terraform state model struct |
| `flatten.go` | SDK response to Terraform model |
| `expand.go` | Terraform model to SDK request |
| `resource_test.go` | Acceptance tests for the resource |
| `data_source_test.go` | Acceptance tests for the data source |
| `list_resource_test.go` | Query test for the list resource |

## Development Workflow

### Running Tests

Tests use [go-vcr](https://github.com/dnaeon/go-vcr) to record and replay HTTP interactions. This means tests run without network access in CI.

```sh
# Run all tests, including the provider and common packages (VCR replay mode, no network needed)
make test

# Run a specific test
make test FILTER=TestAccTenant_basic

# Run tests for a specific package
make test PKG=./internal/services/tenant/...
```

### Recording Cassettes

When writing new tests or updating existing ones, you need to record the HTTP interactions against the real API:

```sh
# Set credentials
export AUTH0_TEAMS_BASE_URL="https://your-team.teams.auth0.com"
export AUTH0_TEAMS_API_TOKEN="your-token"

# Record all cassettes
make test-record

# Record a specific test
make test-record FILTER=TestAccTenant_basic
```

Cassettes are stored in `testdata/recordings/` and committed to the repo. Recording sends real requests, so
check a new cassette before you commit it. Credentials, emails, and domains are redacted automatically, but tenant
names and IDs are not.

### Running E2E Tests (Live API)

For full end-to-end testing without VCR:

```sh
export AUTH0_TEAMS_BASE_URL="https://your-team.teams.auth0.com"
export AUTH0_TEAMS_API_TOKEN="your-token"

# Run all e2e tests
make test-e2e

# Run a specific e2e test
make test-e2e FILTER=TestAccTenant_basic
```

### Linting

```sh
# Run linter
make lint

# Auto-fix issues
make lint-fix
```

### Generating Documentation

```sh
make docs
```

This generates the `docs/` directory from example files in `examples/` and templates in `templates/`.

## Writing a New Resource

1. Create a new package under `internal/services/<name>/`.
2. Implement the files from the convention table above.
3. Use `common.DataSourceSchemaFromResource()` to derive the data source schema from the resource schema (avoids duplication).
4. Register the resource/data source in `internal/provider/provider.go`.
5. Add example files under `examples/resources/teams_<name>/` and `examples/data-sources/teams_<name>/`.
6. Write tests with VCR cassettes.
7. Run `make docs` to regenerate documentation.

## Writing Tests

- Use the VCR pattern from `internal/acctest/acctest.go`.
- Define HCL configs as top-level `const` blocks in the test file.
- Name tests `TestAcc<Resource>_<scenario>`.
- Name cassettes to match: `<resource>_<scenario>`.
- Always set test env vars via `t.Setenv()`.
- `admin_email` is write-only, so it never appears in state. Do not assert on it with `TestCheckResourceAttr`;
  use `TestCheckNoResourceAttr` if you need to prove it stays out of state.
- Test the list resource with a `Query: true` step, and skip it below Terraform 1.14 with
  `tfversion.SkipBelow(tfversion.Version1_14_0)`.
- Use `resource.TestCheckResourceAttrPair` for data source tests.

Example:

```go
func TestAccTenant_basic(t *testing.T) {
    acctest.SetupVCR(t, "tenant_basic")

    t.Setenv("AUTH0_TEAMS_BASE_URL", "https://test.teams.auth0.com")
    t.Setenv("AUTH0_TEAMS_API_TOKEN", "test-token")

    resource.Test(t, resource.TestCase{
        ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories(),
        Steps: []resource.TestStep{
            {
                Config: testAccTenantBasic,
                Check: resource.ComposeAggregateTestCheckFunc(
                    resource.TestCheckResourceAttrSet("teams_tenant.test", "id"),
                ),
            },
        },
    })
}
```

## Commit Guidelines

- Write clear, concise commit messages that describe the "why", not just the "what".
- One logical change per commit.
- Run `make lint` and `make test` before pushing.

## Pull Requests

- Keep PRs focused on a single change.
- Include relevant test coverage.
- Ensure `make lint` and `make test` pass.
- Update examples and re-run `make docs` if the schema changes.

## Available Make Targets

Run `make help` for the full list:

```
make build                                  Build the provider binary
make install                                Install to local Terraform plugins
make fmt                                    Format Go source files
make deps                                   Install the pinned golangci-lint if missing
make lint                                   Run golangci-lint
make lint-fix                               Run golangci-lint with auto-fix

make test                                   Run all tests (VCR replay)
make test FILTER=TestAccTenant_basic        Run a single test
make test PKG=./internal/services/tenant/... Run tests in one package

make test-record                            Record all VCR cassettes
make test-record FILTER=TestAccTenant_basic Record one cassette

make test-e2e                               Run live e2e tests (no VCR)
make test-e2e FILTER=TestAccTenant_basic    Run one e2e test

make test-cover                             Run tests with coverage report
make docs                                   Generate provider documentation
```
