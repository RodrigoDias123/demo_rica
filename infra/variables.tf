variable "name" {
  type = string
  description = "The name of the cluster"
}
variable "nodes" {
  type = number
  description = "Number of nodes"
}
variable "addons" {
  type = set(string)
  description = "The list of minikube addons"
}