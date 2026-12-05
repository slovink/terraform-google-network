provider "google" {
  project = var.project_id
  region  = var.region
}

module "vpc" {
  source       = "../../"
  name         = var.name
  environment  = "test"
  routing_mode = var.routing_mode
  mtu          = var.mtu
  extra_tags   = { terratest = "true" } # used by cleanup janitor
}

output "vpc_name" { value = module.vpc.vpc_name }
output "vpc_id" { value = module.vpc.vpc_id }
output "self_link" { value = module.vpc.self_link }
output "labels" { value = module.vpc.labels }
