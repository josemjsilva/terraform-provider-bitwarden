# A self-contained example: a folder holding a generated database password
# and an SSH deploy key. Run with BW_SESSION (or API key + password) set.
terraform {
  required_providers {
    bitwarden = {
      source = "josemjsilva/bitwarden"
    }
    random = {
      source = "hashicorp/random"
    }
    tls = {
      source = "hashicorp/tls"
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

resource "tls_private_key" "deploy" {
  algorithm = "ED25519"
}

resource "bitwarden_item" "deploy_key" {
  type      = "ssh_key"
  name      = "Deploy key"
  folder_id = bitwarden_folder.infra.id
  ssh_key   = { private_key = tls_private_key.deploy.private_key_openssh }
}

output "deploy_public_key" {
  description = "Register this as a deploy key."
  value       = bitwarden_item.deploy_key.ssh_key.public_key
}
