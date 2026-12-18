# demo_rica

A voting app (vote → Redis → worker → PostgreSQL → result) running on a **minikube** cluster created by **Terraform**, with **Floci** (a local AWS emulator) standing in for AWS inside the cluster.

```
.
├── .devcontainer/        development environment (Docker-in-Docker, terraform, kubectl, helm, minikube, k9s)
├── infra/                Terraform: minikube cluster + Floci + S3 bucket for remote state
│   ├── README.md         guide to testing AWS with Floci
│   └── floci/            git submodule of floci-io/floci (the Helm chart is in charts/floci)
└── app/
    ├── vote/             voting page (FastAPI)
    │   ├── dockerfile    app image
    │   └── ops/          Terraform: image build, load into minikube, Helm install
    ├── worker/           reads votes from Redis and writes them to PostgreSQL (Go)
    ├── result/           shows the results (Next.js)
    └── seed/             generates test votes (Python)
```

## Documentation for each part

| README | What it covers |
|--------|----------------|
| [app/README.md](app/README.md) | Overview of the voting app: the services and how they connect |
| [app/CONVENTIONS.md](app/CONVENTIONS.md) | Rules shared by every service: scripts, variables, health checks |
| [app/vote/README.md](app/vote/README.md) | **vote:** voting page and API (FastAPI). Endpoints, environment variables, how to run and test it |
| [app/worker/README.md](app/worker/README.md) | **worker:** moves votes from Redis to PostgreSQL (Go) |
| [app/result/README.md](app/result/README.md) | **result:** live results page (Next.js) |
| [app/seed/README.md](app/seed/README.md) | **seed:** vote generator for load testing (Python) |
| [infra/README.md](infra/README.md) | Testing AWS with Floci: S3, SQS, SNS, DynamoDB, Lambda, Python tests |
| [infra/floci/charts/floci/README.md](infra/floci/charts/floci/README.md) | Floci Helm chart, from the upstream project |

## How it works

1. **`infra/`** creates a minikube cluster named `demorica` (driver `docker`, inside the devcontainer's Docker).
2. It installs **Floci** in the same cluster with Helm (release `demorica-floci`, namespace `floci`). Floci answers the AWS API (S3, SQS, DynamoDB, IAM, STS, ...) on port **4566**, with any credentials.
3. The `aws` provider in [infra/terraform.tf](infra/terraform.tf) points at `http://localhost:4566`, and the module in [infra/floci.tf](infra/floci.tf) creates the **`terraform-remote-state`** bucket in Floci.
4. **`app/vote/ops/`** uses that bucket as its Terraform **S3 backend**. It builds the `vote` image from the [dockerfile](app/vote/dockerfile), loads it into minikube (`minikube -p demorica image load`) and installs the [app/vote/ops/vote](app/vote/ops/vote) chart in the `vote` namespace. The chart contains the vote app (2 replicas) and a Redis (`redis-vote`).

Floci runs inside the cluster. For Terraform and the AWS CLI to reach it at `localhost:4566` you need a **port-forward**, which must be running whenever you use the `aws` provider or the S3 backend.

> Floci keeps its data **in memory**. If the Floci pod restarts, you lose the bucket and the `app/vote/ops` state stored in it.

## Tools, providers and links

### Tools

Everything comes installed in the devcontainer except the AWS CLI. Outside the devcontainer (Linux amd64), install each tool with the command below. For other systems or architectures, follow the documentation link.

| Tool | Version in the devcontainer | Used for | Where to get it |
|------|-----------------------------|----------|-----------------|
| Terraform | `1.17.3` (**required**: [infra/terraform.tf](infra/terraform.tf) demands exactly this version) | creating the infra and installing the app | [developer.hashicorp.com/terraform/install](https://developer.hashicorp.com/terraform/install) · [releases](https://releases.hashicorp.com/terraform/) |
| Docker | `29.10` | minikube runs its nodes as containers; builds the `vote` image | [docs.docker.com/engine/install](https://docs.docker.com/engine/install/) |
| minikube | `1.39.0` | local Kubernetes cluster (Kubernetes `v1.37.0`) | [minikube.sigs.k8s.io/docs/start](https://minikube.sigs.k8s.io/docs/start/) |
| kubectl | `1.38.0` | cluster commands, port-forward | [kubernetes.io/docs/tasks/tools](https://kubernetes.io/docs/tasks/tools/) |
| Helm | `4.3.3` | Floci and vote charts (`helm test`, `helm list`) | [helm.sh/docs/intro/install](https://helm.sh/docs/intro/install/) |
| k9s | `0.60.0` | terminal UI for the cluster | [k9scli.io](https://k9scli.io/) · [github.com/derailed/k9s](https://github.com/derailed/k9s/releases) |
| AWS CLI v2 | not installed | testing Floci | [docs.aws.amazon.com/cli/…/getting-started-install](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html) |
| git | — | fetching the Floci submodule | [git-scm.com/downloads](https://git-scm.com/downloads) |

Manual install on Linux amd64:

```bash
# Terraform 1.17.3 (exactly this version)
curl -fsSLO https://releases.hashicorp.com/terraform/1.17.3/terraform_1.17.3_linux_amd64.zip
unzip terraform_1.17.3_linux_amd64.zip terraform && sudo install terraform /usr/local/bin/ && rm terraform terraform_1.17.3_linux_amd64.zip

# Docker
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER          # then log out and back in; minikube does not run as root

# minikube
curl -fsSLO https://storage.googleapis.com/minikube/releases/latest/minikube-linux-amd64
sudo install minikube-linux-amd64 /usr/local/bin/minikube && rm minikube-linux-amd64

# kubectl
curl -fsSLO "https://dl.k8s.io/release/$(curl -fsSL https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl"
sudo install kubectl /usr/local/bin/ && rm kubectl

# Helm
curl -fsSL https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-4 | bash

# k9s
curl -fsSL -o /tmp/k9s.deb https://github.com/derailed/k9s/releases/download/v0.60.0/k9s_linux_amd64.deb
sudo dpkg -i /tmp/k9s.deb && rm /tmp/k9s.deb

# AWS CLI v2
curl -fsSL https://awscli.amazonaws.com/awscli-exe-linux-x86_64.zip -o /tmp/awscliv2.zip
unzip -q /tmp/awscliv2.zip -d /tmp && sudo /tmp/aws/install && rm -rf /tmp/aws /tmp/awscliv2.zip
```

Before piping a downloaded script into `bash` or `sh`, read what it does.

### Terraform providers and modules

You don't install these by hand: `terraform init` downloads them from the Terraform Registry at the versions pinned in the code, and `.terraform.lock.hcl` checks their hashes.

| Provider / module | Version | Used in | Used for | Links |
|-------------------|---------|---------|----------|-------|
| `scott-the-programmer/minikube` | `0.8.1` | `infra/` | creates the minikube cluster | [registry](https://registry.terraform.io/providers/scott-the-programmer/minikube/0.8.1/docs) · [GitHub](https://github.com/scott-the-programmer/terraform-provider-minikube) |
| `hashicorp/helm` | `3.3.0` | `infra/`, `app/vote/ops/` | installs the Floci and vote charts | [registry](https://registry.terraform.io/providers/hashicorp/helm/3.3.0/docs) · [GitHub](https://github.com/hashicorp/terraform-provider-helm) |
| `hashicorp/aws` | `6.75.0` | `infra/` | talks to Floci as if it were AWS | [registry](https://registry.terraform.io/providers/hashicorp/aws/6.75.0/docs) · [GitHub](https://github.com/hashicorp/terraform-provider-aws) |
| `kreuzwerker/docker` | `4.7.0` | `app/vote/ops/` | builds the `vote` image | [registry](https://registry.terraform.io/providers/kreuzwerker/docker/4.7.0/docs) · [GitHub](https://github.com/kreuzwerker/terraform-provider-docker) |
| `hashicorp/null` | `3.3.2` | `app/vote/ops/` | runs `minikube image load` | [registry](https://registry.terraform.io/providers/hashicorp/null/3.3.2/docs) · [GitHub](https://github.com/hashicorp/terraform-provider-null) |
| module `terraform-aws-modules/s3-bucket/aws` | not pinned (uses the latest) | `infra/floci.tf` | creates the `terraform-remote-state` bucket | [registry](https://registry.terraform.io/modules/terraform-aws-modules/s3-bucket/aws/latest) · [GitHub](https://github.com/terraform-aws-modules/terraform-aws-s3-bucket) |

Useful documentation:
- [Terraform S3 backend](https://developer.hashicorp.com/terraform/language/backend/s3), used in `app/vote/ops/terraform.tf`
- [Terraform workspaces](https://developer.hashicorp.com/terraform/language/state/workspaces), for the `dev` workspace in `app/vote/ops`
- [`TF_DATA_DIR`](https://developer.hashicorp.com/terraform/cli/config/environment-variables#tf_data_dir)

### Floci

| What | Link |
|------|------|
| Repository (the `infra/floci` submodule) | [github.com/floci-io/floci](https://github.com/floci-io/floci) |
| Website and documentation | [floci.io](https://floci.io) |
| Installing on Kubernetes with Helm | [floci.io/floci/getting-started/kubernetes](https://floci.io/floci/getting-started/kubernetes/) |
| Helm chart (local) | [infra/floci/charts/floci](infra/floci/charts/floci) · [values.yaml](infra/floci/charts/floci/values.yaml) |
| Supported AWS services (local) | [infra/floci/docs/services](infra/floci/docs/services) |
| Configuration variables (local) | [environment-variables.md](infra/floci/docs/configuration/environment-variables.md) |
| This project's testing guide | [infra/README.md](infra/README.md) |

### Devcontainer

| What | Link |
|------|------|
| VS Code Dev Containers extension | [marketplace.visualstudio.com/…remote-containers](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers) |
| devcontainer.json reference | [containers.dev](https://containers.dev/implementors/json_reference/) |
| Features used: `docker-in-docker`, `terraform`, `kubectl-helm-minikube` | [github.com/devcontainers/features](https://github.com/devcontainers/features/tree/main/src) |
| Base image `mcr.microsoft.com/devcontainers/base:ubuntu-24.04` | [github.com/devcontainers/images](https://github.com/devcontainers/images/tree/main/src/base-ubuntu) |

### Vote app

| What | Link |
|------|------|
| uv (the Python package manager used in the `dockerfile`) | [docs.astral.sh/uv](https://docs.astral.sh/uv/) |
| FastAPI | [fastapi.tiangolo.com](https://fastapi.tiangolo.com/) |
| Redis image | [hub.docker.com/_/redis](https://hub.docker.com/_/redis) |

## First run

### 1. Open the devcontainer

Open the folder in VS Code and choose **Reopen in Container**. The `postCreateCommand` installs k9s and runs `terraform init` in `infra/`.

### 2. Fetch the Floci submodule

```bash
git submodule update --init infra/floci
ls infra/floci/charts/floci     # should list Chart.yaml, values.yaml, templates/...
```

Without this step `infra/floci` stays empty and the `helm_release` fails.

### 3. Set the infra variables

Create `infra/terraform.tfvars`. The file is in `.gitignore`.

```hcl
name   = "demorica"          # must be "demorica": app/vote/ops uses that minikube profile
nodes  = 1
addons = ["default-storageclass", "storage-provisioner"]
```

### 4. Create the cluster and Floci (phase 1)

```bash
cd infra
terraform init
terraform apply -target=helm_release.floci
```

This creates only the cluster and Floci. The bucket waits for phase 2, because Floci is not reachable at `localhost:4566` yet.

Check that everything is running:

```bash
kubectl config current-context        # demorica
kubectl get nodes
kubectl -n floci get pods,svc         # pod demorica-floci-... Running, service demorica-floci:4566
```

### 5. Connect to Floci (port-forward)

In a **separate terminal** that you leave open:

```bash
kubectl -n floci port-forward svc/demorica-floci 4566:4566
```

Test the connection:

```bash
curl http://localhost:4566/_floci/health
```

### 6. Create the remote state bucket (phase 2)

```bash
cd infra
terraform apply
```

### 7. Install the vote app

The devcontainer sets `TF_DATA_DIR=/home/vscode/.terraform-data` for every directory. Give `ops` its own folder so it doesn't overwrite the `infra/` working data:

```bash
cd app/vote/ops
export TF_DATA_DIR=$HOME/.terraform-data-vote

terraform init                      # connects to the S3 backend in Floci (the port-forward must be running)
terraform workspace new dev         # first time only; afterwards: terraform workspace select dev
terraform apply
```

The workspace must be `dev`, because [helm.tf](app/vote/ops/helm.tf) reads `vote-${terraform.workspace}-values.yaml`, that is [vote-dev-values.yaml](app/vote/ops/vote-dev-values.yaml).

Open the app:

```bash
kubectl -n vote get pods
kubectl -n vote port-forward svc/vote 8000:8000
# http://localhost:8000
```

## Testing AWS with Floci

> The full testing guide (S3, SQS, SNS, DynamoDB, Secrets Manager, SSM, IAM, Lambda, Python tests and in-cluster tests) is in [infra/README.md](infra/README.md). This section is a summary.

With the port-forward from step 5 running, any AWS tool works when pointed at `http://localhost:4566`. Any credentials will do.

### Install the AWS CLI

The devcontainer doesn't include the AWS CLI. To install version 2:

```bash
curl -fsSL "https://awscli.amazonaws.com/awscli-exe-linux-$(uname -m).zip" -o /tmp/awscliv2.zip
unzip -q /tmp/awscliv2.zip -d /tmp && sudo /tmp/aws/install && rm -rf /tmp/aws /tmp/awscliv2.zip
aws --version
```

Alternatively, without installing anything, use `docker run --rm --network host -e AWS_ACCESS_KEY_ID -e AWS_SECRET_ACCESS_KEY -e AWS_DEFAULT_REGION -e AWS_ENDPOINT_URL amazon/aws-cli` in place of `aws`.

### Configure the terminal

```bash
export AWS_ACCESS_KEY_ID=test
export AWS_SECRET_ACCESS_KEY=test
export AWS_DEFAULT_REGION=us-east-1
export AWS_ENDPOINT_URL=http://localhost:4566
```

With `AWS_ENDPOINT_URL` set, you don't need `--endpoint-url` on every command.

### Examples

```bash
# S3
aws s3 ls                                               # lists terraform-remote-state
aws s3 ls s3://terraform-remote-state --recursive       # the vote state: env:/dev/vote-app/terraform.tfstate
aws s3 mb s3://test
echo hello > /tmp/hello.txt && aws s3 cp /tmp/hello.txt s3://test/
aws s3 ls s3://test

# SQS
aws sqs create-queue --queue-name votes
aws sqs send-message --queue-url http://localhost:4566/000000000000/votes --message-body '{"vote":"a"}'
aws sqs receive-message --queue-url http://localhost:4566/000000000000/votes

# DynamoDB
aws dynamodb create-table --table-name votes \
  --attribute-definitions AttributeName=id,AttributeType=S \
  --key-schema AttributeName=id,KeyType=HASH --billing-mode PAY_PER_REQUEST
aws dynamodb list-tables

# STS
aws sts get-caller-identity
```

### From inside the cluster

Pods don't use the port-forward. They reach Floci through the service DNS name:

```
http://demorica-floci.floci.svc.cluster.local:4566
```

Quick test with a temporary pod:

```bash
kubectl run awscli --rm -it --restart=Never --image=amazon/aws-cli \
  --env AWS_ACCESS_KEY_ID=test --env AWS_SECRET_ACCESS_KEY=test --env AWS_DEFAULT_REGION=us-east-1 \
  -- --endpoint-url http://demorica-floci.floci.svc.cluster.local:4566 s3 ls
```

The chart also ships its own tests (S3 and SQS):

```bash
helm test demorica-floci -n floci --logs
```

### With Terraform

Use the same `provider "aws"` block as [infra/terraform.tf](infra/terraform.tf): `test` credentials, the `skip_*` options, `s3_use_path_style = true` and `endpoints { ... = "http://localhost:4566" }`.

## Day to day

```bash
# after restarting the devcontainer
minikube -p demorica status
minikube -p demorica start                                    # if it is stopped
kubectl -n floci port-forward svc/demorica-floci 4566:4566    # in a separate terminal

# change the vote app and reinstall it
cd app/vote/ops && export TF_DATA_DIR=$HOME/.terraform-data-vote
terraform workspace select dev && terraform apply

# look at the cluster
k9s
```

## Tearing everything down

```bash
cd app/vote/ops && export TF_DATA_DIR=$HOME/.terraform-data-vote
terraform destroy                     # with the port-forward running

minikube delete -p demorica           # deletes the cluster, Floci and everything in it
rm -f infra/terraform.tfstate infra/terraform.tfstate.backup
```

Don't run `terraform destroy` in `infra/`: the bucket is versioned and holds the `ops` state file, and the module won't delete a bucket that isn't empty. Deleting the cluster is simpler.

## Troubleshooting

| Symptom | Cause and fix |
|---------|---------------|
| `path "…/infra/floci/charts/floci" not found` | The submodule wasn't fetched. Run `git submodule update --init infra/floci`. |
| `dial tcp 127.0.0.1:4566: connect: connection refused` | The port-forward to Floci isn't running (step 5). |
| `NoSuchBucket: terraform-remote-state` in `ops` | Infra phase 2 is missing, or the Floci pod restarted and lost its data. Run `terraform apply` in `infra/` again. |
| `open …/vote-default-values.yaml` | You're in the `default` workspace. Run `terraform workspace select dev`. |
| Terraform asks for `init` every time you switch directories | `ops` is missing `export TF_DATA_DIR=$HOME/.terraform-data-vote`. |
| `profile "demorica" not found` | The infra `name` isn't `demorica`. |
