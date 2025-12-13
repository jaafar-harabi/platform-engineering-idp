module "eks" {
  source  = "../../modules/eks"
  project = var.project
  region  = var.aws_region
}
