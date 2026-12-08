# Security Policy

This provider handles vault secrets, so security reports are taken seriously.

## Reporting a vulnerability

Do not open a public issue. Report it privately through [GitHub Security Advisories](https://github.com/josemjsilva/terraform-provider-bitwarden/security/advisories/new), and include steps to reproduce.

Expect an acknowledgement within a week. Fixes are released as a patch version.

## Supported versions

Only the latest release receives fixes.

## Scope

In scope:

- the provider leaking secrets through logs, error messages or process arguments;
- the provider writing secrets anywhere other than the vault and the Terraform state.

Out of scope:

- secrets stored in Terraform state, which is how Terraform works; protect your state backend;
- vulnerabilities in the Bitwarden CLI or server, which go to [Bitwarden](https://bitwarden.com/help/is-bitwarden-audited/#vulnerability-disclosure-program).
