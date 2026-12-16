terraform {
  required_version = ">= 1.7.3, < 2.0.0"
  required_providers {
    minikube = {
      source  = "scott-the-programmer/minikube"
      version = "0.8.1"
    }
    helm = {
      source  = "hashicorp/helm"
      version = "3.3.0"
    }
  }
}

provider "minikube" {
  kubernetes_version = "v1.37.0"
}
provider "helm" {
  kubernetes = {
    host = minikube_cluster.cluster.host
    client_certificate = minikube_cluster.cluster.client_certificate
    cluster_ca_certificate = minikube_cluster.cluster.cluster_ca_certificate
    client_key = minikube_cluster.cluster.client_key
  }
}


