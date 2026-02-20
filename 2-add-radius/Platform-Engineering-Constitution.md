# Platform Engineering Constitution — Contoso

## 1. Organization Overview

This document codifies the platform engineering standards for **Contoso**. It serves as the authoritative reference for cloud infrastructure decisions, approved tooling, deployment practices, and governance policies. All teams must align infrastructure work with the standards defined here.

## 2. Cloud Providers

### Approved Providers

| Provider | Primary Use Cases | Region(s) |
|----------|------------------|-----------|
| **Microsoft Azure** | AKS, Azure Container Registry, Azure VNets, Azure Key Vault | `westus2` |
| **Amazon Web Services** | EKS, ECR, VPCs, AWS Secrets Manager | `us-west-2` |

### Provider Guidelines

- Workloads may run on either Azure or AWS based on team requirements.
- Cross-cloud connectivity is not assumed; workloads should be self-contained within a single provider unless explicitly architected otherwise.
- New provider adoption requires amendment to this constitution.

## 3. Compute Platform

### Target Platform

- **Kubernetes** — managed clusters only.
  - **Azure**: Azure Kubernetes Service (AKS)
  - **AWS**: Elastic Kubernetes Service (EKS)

### Cluster Standards

- No specific Kubernetes version constraint; use the latest stable version offered by the managed service.
- Clusters must use managed node pools / node groups (no self-managed nodes).
- Enable auto-scaling on node pools.
- Use separate clusters for `dev`, `staging`, and `production` environments.
- Enable control plane logging and audit logging.

### Container Standards

- Container images must be stored in the provider's managed registry (ACR for Azure, ECR for AWS).
- Images must not run as root. Use non-root user in Dockerfiles.
- Images must have health check endpoints (`/healthz`, `/readyz`).
- Use multi-stage builds to minimize image size.

## 4. Infrastructure Policies

### Governance

- No existing policies imported at this time.
- Teams are encouraged to adopt OPA/Gatekeeper or Kyverno for Kubernetes policy enforcement as the platform matures.

### Recommended Future Policies

- Enforce resource quotas and limit ranges per namespace.
- Require pod security standards (restricted profile).
- Deny privileged containers in all environments.

## 5. Infrastructure as Code

### Approved Tooling

| Tool | Purpose |
|------|---------|
| **Terraform** | All cloud infrastructure provisioning |

### Module Sources

- **Primary**: [Terraform Public Registry](https://registry.terraform.io/)
- Use well-maintained, verified modules where available.
- Pin module versions explicitly (e.g., `version = "~> 3.0"`).

### Terraform Conventions

#### Project Structure

```
infrastructure/
├── environments/
│   ├── dev/
│   │   ├── main.tf
│   │   ├── variables.tf
│   │   ├── outputs.tf
│   │   └── terraform.tfvars
│   ├── staging/
│   └── production/
├── modules/
│   └── <custom-modules>/
├── backend.tf
└── providers.tf
```

#### Standards

- Use remote state backends (Azure Storage / S3 + DynamoDB).
- Enable state locking.
- One state file per environment.
- Use `terraform fmt` and `terraform validate` in CI.
- All variables must have descriptions and type constraints.
- Use `locals` for computed values; avoid hardcoding.

#### Versioning

- Semantic versioning for custom modules (`MAJOR.MINOR.PATCH`).
- Tag releases in source control.

## 6. Deployment Standards

### Approved Regions

| Provider | Region | Identifier |
|----------|--------|------------|
| Azure | US West 2 | `westus2` |
| AWS | US West 2 | `us-west-2` |

- All resources must be deployed to approved regions only.
- No exceptions without written approval and amendment to this document.

### Naming Conventions

Resources must follow this pattern:

```
<org>-<env>-<region>-<service>-<resource-type>
```

| Component | Values | Example |
|-----------|--------|---------|
| `org` | `contoso` | `contoso` |
| `env` | `dev`, `stg`, `prod` | `dev` |
| `region` | `wus2` | `wus2` |
| `service` | Application or service name | `todoapp` |
| `resource-type` | Resource abbreviation | `aks`, `rg`, `vnet`, `ecr` |

**Examples:**
- `contoso-prod-wus2-todoapp-aks`
- `contoso-dev-wus2-todoapp-rg`
- `contoso-stg-wus2-todoapp-vnet`

### Required Tags / Labels

All cloud resources must include the following tags:

| Tag Key | Description | Example |
|---------|-------------|---------|
| `environment` | Deployment environment | `dev`, `staging`, `production` |
| `team` | Owning team | `platform`, `backend` |
| `service` | Application or service name | `todoapp` |
| `managed-by` | IaC tool managing the resource | `terraform` |
| `cost-center` | Cost allocation identifier | `eng-001` |

## 7. Network Architecture

### Topology

- **Simple VNet/VPC per environment** — each environment (`dev`, `staging`, `production`) gets its own isolated virtual network.
- No cross-environment peering by default.

### Azure VNet Standards

| Subnet | CIDR (example) | Purpose |
|--------|----------------|---------|
| `aks-nodes` | `10.1.0.0/16` | AKS node pool |
| `services` | `10.2.0.0/24` | Internal services (Redis, PostgreSQL) |

### AWS VPC Standards

| Subnet | CIDR (example) | Purpose |
|--------|----------------|---------|
| `eks-nodes` | `10.1.0.0/16` | EKS node pool |
| `services` | `10.2.0.0/24` | Managed services (ElastiCache, RDS) |

### Network Policies

- Use Kubernetes NetworkPolicies to restrict pod-to-pod traffic.
- Deny all ingress by default; explicitly allow required traffic.
- Egress to the internet should be routed through a NAT gateway.

## 8. Security & Secrets

### Secret Management

- **Primary**: Kubernetes Secrets with encryption at rest.
- Enable envelope encryption on AKS (Azure Key Vault KMS plugin) and EKS (AWS KMS envelope encryption).
- Secrets must never be committed to source control.
- Use Sealed Secrets or External Secrets Operator for GitOps workflows.

### Access Control

- RBAC enabled on all clusters.
- Integrate cluster authentication with the organization's identity provider (Azure AD for AKS, IAM for EKS).
- Follow the principle of least privilege for service accounts and IAM roles.
- Rotate credentials and tokens on a regular cadence.

## 9. Appendix

### Referenced Standards

- [Terraform Public Registry](https://registry.terraform.io/)
- [AKS Best Practices](https://learn.microsoft.com/en-us/azure/aks/best-practices)
- [EKS Best Practices](https://aws.github.io/aws-eks-best-practices/)
- [Kubernetes Pod Security Standards](https://kubernetes.io/docs/concepts/security/pod-security-standards/)

### Change Log

| Date | Author | Change |
|------|--------|--------|
| 2026-02-20 | Platform Team | Initial constitution created |
