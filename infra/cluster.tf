locals {
  name= var.name
  nodes = var.nodes
  addons = var.addons
  driver = "docker"
}

resource "minikube_cluster" "cluster" {
    cluster_name = local.name
    nodes = local.nodes
    addons = local.addons
}