
resource "docker_image" "vote" {
  name = "vote"

  build {
    context    = "${path.cwd}/../../vote"
    dockerfile = "${path.cwd}/../../vote/dockerfile"
  }
}

resource "null_resource" "minikube_upload" {
  triggers = {
    vote_image = docker_image.vote.image_id
  }

  provisioner "local-exec" {
    command = "minikube -p demorica image load ${docker_image.vote.name}:latest"
  }
}

resource "helm_release" "vote" {
  name             = "vote"
  chart            = "${path.cwd}/vote"
  namespace        = "vote"
  create_namespace = true
  force_update     = true
  values = [
    file("${path.cwd}/vote-${terraform.workspace}-values.yaml")
  ]

  depends_on = [null_resource.minikube_upload]
}
