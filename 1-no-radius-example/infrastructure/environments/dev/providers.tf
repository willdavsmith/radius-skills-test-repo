terraform {
  required_version = ">= 1.5.0"

  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 3.0"
    }
  }

  backend "azurerm" {
    resource_group_name  = "contoso-dev-wus2-tfstate-rg"
    storage_account_name = "contosotfstatedev"
    container_name       = "tfstate"
    key                  = "todoapp.terraform.tfstate"
  }
}

provider "azurerm" {
  features {}
}
