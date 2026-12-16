variable "name" {
    type  = string
    description = "The name of the resource."
   
}

variable "nodes" {
    type = number
    description = "The number of nodes"   
}

variable "addons" {
    type = list(string)
    description = "The list of minikube addons"
}