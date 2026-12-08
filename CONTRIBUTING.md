# Contributing

## Development setup

You need:

- [Go](https://go.dev/dl/) (version in `go.mod`)
- [Terraform](https://developer.hashicorp.com/terraform/install)
- The [Bitwarden CLI](https://bitwarden.com/help/cli/)
- [golangci-lint](https://golangci-lint.run/) (optional, CI runs it)

Common tasks:

```sh
make build      # build ./terraform-provider-bitwarden
make test       # unit tests
make lint       # golangci-lint
make generate   # regenerate docs/ from the schema, templates/ and examples/
```

### Run your local build with Terraform

Point Terraform at the repository directory with a CLI config file:

```hcl
# dev.tfrc
provider_installation {
  dev_overrides {
    "josemjsilva/bitwarden" = "/path/to/terraform-provider-bitwarden"
  }
  direct {}
}
```

```sh
make build
export TF_CLI_CONFIG_FILE=$PWD/dev.tfrc
export BW_SESSION=$(bw unlock --raw)
cd examples/complete && terraform plan
```

With a dev override, Terraform uses the local binary directly. Run `terraform init` only if the configuration uses other providers.

Use a throwaway Bitwarden account for testing. Even with a dev build, the provider reads and writes a real vault.

## Workflow

This project uses trunk-based development:

- `main` is always releasable, and CI must pass on every commit to it.
- Work on short-lived branches, and open a pull request against `main`. Branches merge by squash.
- Write commit messages as [Conventional Commits](https://www.conventionalcommits.org/), e.g. `feat: support ssh keys` or `fix: keep linked fields on update`. Release notes are grouped from them.
- If you change a schema description, a file in `templates/` or a file in `examples/`, run `make generate` and commit the updated `docs/`. CI fails when `docs/` is stale.

## Project layout

```
internal/bitwarden/   thin wrapper around the bw CLI (auth, CRUD, serialized calls)
internal/provider/    Terraform provider, resources and Terraform <-> Bitwarden mapping
examples/             examples embedded in the docs (and examples/complete/ to try end to end)
templates/            doc templates for tfplugindocs
docs/                 generated registry docs, do not edit by hand
```
