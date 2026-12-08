terraform {
  required_providers {
    bitwarden = {
      source = "josemjsilva/bitwarden"
    }
  }
}

# Reuse an unlocked CLI session:
#   export BW_SESSION=$(bw unlock --raw)
#
# Or let the provider log in with a personal API key and unlock:
#   export BW_CLIENTID=user.xxxx BW_CLIENTSECRET=xxxx BW_PASSWORD=xxxx
provider "bitwarden" {}
