terraform {
  required_providers {
    teams = {
      source = "auth0/teams"
    }
  }
}

provider "teams" {
  team_slug = var.team_slug
  api_token = var.api_token
}

variable "team_slug" {
  type        = string
  description = "The Auth0 Teams team slug"
}

variable "api_token" {
  type        = string
  sensitive   = true
  description = "The Auth0 Teams API token"
}
