data "bitwarden_collection" "prod" {
  organization_id = data.bitwarden_organization.team.id
  name            = "Infra/Prod"
}
