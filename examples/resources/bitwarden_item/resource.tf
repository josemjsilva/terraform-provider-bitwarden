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
