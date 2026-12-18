terraform {

  backend "s3" {
    bucket       = "terraform-remote-state"
    key          = "vote-app/terraform.tfstate"
    region       = "us-east-1"
    use_lockfile = true
    encrypt      = true

    endpoints = {
      s3  = "http://localhost:4566"
      sts = "http://localhost:4566"
      iam = "http://localhost:4566"
    }
    access_key                  = "test"
    secret_key                  = "test"
    allowed_account_ids         = ["000000000000"]
    skip_credentials_validation = true
    skip_region_validation      = true
    use_path_style              = true

  }

  required_providers {
    helm = {
      source  = "hashicorp/helm"
      version = "3.3.0"
    }
    docker = {
      source  = "kreuzwerker/docker"
      version = "4.7.0"
    }
     null = {
      source  = "hashicorp/null"
      version = "3.3.2"
    }
  }
}

provider "helm" {
  # connect to minikube cluster using minikube cli
  kubernetes = {
    config_path = "~/.minikube/kubeconfig"
  }
}

provider "docker" {
}
