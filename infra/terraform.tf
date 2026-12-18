terraform {
  required_version = "v1.17.3"
  required_providers {
    minikube = {
      source  = "scott-the-programmer/minikube"
      version = "0.8.1"
    }
    helm = {
      source  = "hashicorp/helm"
      version = "3.3.0"
    }
    aws = {
      source  = "hashicorp/aws"
      version = "6.75.0"
    }
  }
}

provider "minikube" {
  kubernetes_version = "v1.37.0"
}

provider "helm" {
  kubernetes = {
    host                   = minikube_cluster.cluster.host
    client_certificate     = minikube_cluster.cluster.client_certificate
    cluster_ca_certificate = minikube_cluster.cluster.cluster_ca_certificate
    client_key             = minikube_cluster.cluster.client_key
  }
}

provider "aws" {
  region     = "us-east-1"
  access_key = "test"
  secret_key = "test"

  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_requesting_account_id  = true
  s3_use_path_style           = true

  endpoints {
    dynamodb       = "http://localhost:4566"
    iam            = "http://localhost:4566"
    secretsmanager = "http://localhost:4566"
    s3             = "http://localhost:4566"
    sns            = "http://localhost:4566"
    sqs            = "http://localhost:4566"
    ssm            = "http://localhost:4566"
    sts            = "http://localhost:4566"
  }
}
