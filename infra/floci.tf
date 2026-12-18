
resource "helm_release" "floci" {
  name = "${local.name}-floci"
  chart = "${path.cwd}/floci/charts/floci"
  namespace = "floci"
  create_namespace = true

  depends_on = [minikube_cluster.cluster]
  
}

module "tf_remote_state_s3_bucket" {
  source = "terraform-aws-modules/s3-bucket/aws"

  bucket = "terraform-remote-state"
  acl    = "private"

  control_object_ownership = true
  object_ownership         = "ObjectWriter"

  versioning = {
    enabled = true
  }

  depends_on = [helm_release.floci]
}

