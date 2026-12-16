resource "helm_release" "floci" {
    name = "${local.name}-floci"
    chart="${path.cwd}/floci/charts/floci"
    namespace = "floci"
    create_namespace = true
}

