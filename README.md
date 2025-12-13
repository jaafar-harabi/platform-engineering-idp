# platform-engineering-idp

Reference Internal Developer Platform (IDP) project showcasing:
- Terraform (AWS VPC + EKS)
- GitHub Actions (CI + security scanning)
- GitOps (ArgoCD)
- Kubernetes packaging (Helm)
- Platform add-ons (observability, policies)

## Architecture
- App: Go API (`services/api`)
- CI: `.github/workflows/ci.yml` builds and pushes image to GHCR
- CD: ArgoCD deploys Helm chart from this repo
- IaC: Terraform provisions VPC + EKS (`infra/terraform`)

## Repo Structure
- `services/api` - sample service + Dockerfile
- `deploy/helm/api` - Helm chart
- `deploy/gitops` - ArgoCD Applications + env values
- `infra/terraform` - IaC for AWS
- `platform/addons` - optional platform components

## Quickstart (local)
```bash
make preflight
make docker-build
docker run -p 8080:8080 platform-idp-api:local
curl http://localhost:8080/healthz
