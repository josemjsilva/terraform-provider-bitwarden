resource "bitwarden_item" "database" {
  type      = "login"
  name      = "Prod database"
  folder_id = bitwarden_folder.infra.id

  login = {
    username = "admin"
    password = random_password.database.result
    uris = [
      { uri = "postgres://db.example.com:5432", match = "host" },
    ]
  }

  fields = [
    { name = "port", value = "5432" },
    { name = "replication_token", value = var.replication_token, type = "hidden" },
  ]
}

resource "bitwarden_item" "runbook" {
  type  = "secure_note"
  name  = "DB failover runbook"
  notes = "1. Promote replica\n2. Update DNS"
}

resource "bitwarden_item" "corporate_card" {
  type = "card"
  name = "Corporate card"
  card = {
    cardholder_name = "Jane Doe"
    brand           = "Visa"
    number          = var.card_number
    exp_month       = "12"
    exp_year        = "2030"
  }
}

resource "bitwarden_item" "me" {
  type = "identity"
  name = "Personal details"
  identity = {
    first_name = "Jane"
    last_name  = "Doe"
    email      = "jane@example.com"
  }
}

resource "tls_private_key" "deploy" {
  algorithm = "ED25519"
}

resource "bitwarden_item" "deploy_key" {
  type    = "ssh_key"
  name    = "GitHub deploy key"
  ssh_key = { private_key = tls_private_key.deploy.private_key_openssh }
}

# Store an item in an organization (shared) vault instead of your personal one.
data "bitwarden_organization" "team" {
  name = "Acme Engineering"
}

data "bitwarden_collection" "prod" {
  organization_id = data.bitwarden_organization.team.id
  name            = "Infra/Prod"
}

resource "bitwarden_item" "shared_api_key" {
  type            = "login"
  name            = "Payments API"
  organization_id = data.bitwarden_organization.team.id
  collection_ids  = [data.bitwarden_collection.prod.id]

  login = {
    username = "payments-service"
    password = var.payments_api_key
  }
}
