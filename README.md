# Terraform Provider for Bitwarden

[![CI](https://github.com/josemjsilva/terraform-provider-bitwarden/actions/workflows/ci.yml/badge.svg)](https://github.com/josemjsilva/terraform-provider-bitwarden/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/josemjsilva/terraform-provider-bitwarden)](https://github.com/josemjsilva/terraform-provider-bitwarden/releases)
[![License: MPL-2.0](https://img.shields.io/badge/License-MPL_2.0-blue.svg)](LICENSE)

Manage a [Bitwarden](https://bitwarden.com) vault with Terraform. It supports folders plus five item types: logins, secure notes, cards, identities and SSH keys.

The provider drives the official [Bitwarden CLI](https://bitwarden.com/help/cli/) (`bw`), so it works with bitwarden.com, the EU cloud and self-hosted servers.

## Requirements

- Terraform 1.0 or later
- The [Bitwarden CLI](https://bitwarden.com/help/cli/) installed on the machine that runs Terraform

## Usage

```hcl
terraform {
  required_providers {
    bitwarden = {
      source = "josemjsilva/bitwarden"
    }
  }
}

provider "bitwarden" {}

resource "bitwarden_folder" "infra" {
  name = "Infra"
}

resource "random_password" "db" {
  length = 32
}

resource "bitwarden_item" "db" {
  type      = "login"
  name      = "Prod database"
  folder_id = bitwarden_folder.infra.id

  login = {
    username = "admin"
    password = random_password.db.result
    uris     = [{ uri = "postgres://db.example.com:5432", match = "host" }]
  }
}
```

### Authentication

Reuse an unlocked CLI session:

```sh
export BW_SESSION=$(bw unlock --raw)
terraform apply
```

Or log in with a [personal API key](https://bitwarden.com/help/personal-api-key/). The master password is still needed, because Bitwarden encrypts the vault with it:

```sh
export BW_CLIENTID=user.xxxx BW_CLIENTSECRET=xxxx BW_PASSWORD=xxxx
terraform apply
```

The [provider documentation](docs/index.md) lists every option. The [item resource docs](docs/resources/item.md) cover all five item types.

## Good to know

- **Secrets end up in Terraform state.** Plan output masks them, but the state file holds them in plain text, so use an encrypted backend.
- **Unlocking ends your terminal's session.** When the provider unlocks with the master password, Bitwarden invalidates any `BW_SESSION` you exported earlier. Pass that session to the provider instead to keep it working.
- **`bw` calls run one at a time.** The CLI isn't safe to run concurrently, so large configurations apply slower than you might expect.

## Contributing

Bug reports and pull requests are welcome. [CONTRIBUTING.md](CONTRIBUTING.md) covers the development setup and workflow, and [RELEASING.md](RELEASING.md) explains how releases are published.

## License

[MPL-2.0](LICENSE)
