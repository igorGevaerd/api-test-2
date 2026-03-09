# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This repository contains a simple Go API deployed to AWS ECS, with infrastructure managed via Terraform and CI/CD via GitHub Actions.

## Repository Structure

```
.
├── api/                  # Go application source
│   ├── main.go
│   ├── go.mod / go.sum
│   └── Dockerfile
├── terraform/            # AWS infrastructure (ECS, ECR, networking, IAM)
└── .github/workflows/    # CI/CD pipelines
```

## Go API Commands

```bash
# Run the API locally
go run ./api/...

# Build the binary
go build -o bin/api ./api/...

# Run all tests
go test ./api/...

# Run a single test
go test ./api/... -run TestFunctionName

# Run tests with verbose output
go test -v ./api/...

# Lint (requires golangci-lint)
golangci-lint run ./api/...

# Format code
gofmt -w ./api/
```

## Docker

```bash
# Build image
docker build -t api ./api

# Run container locally
docker run -p 8080:8080 api
```

## Terraform

```bash
# Initialize
terraform -chdir=terraform init

# Plan
terraform -chdir=terraform plan

# Apply
terraform -chdir=terraform apply
```

## Architecture

- **Go API**: HTTP server containerized via Docker, deployed to AWS ECS (Fargate). The image is stored in ECR.
- **Terraform**: Manages ECS cluster, ECS task definition/service, ECR repository, VPC/networking, IAM roles, and any load balancer.
- **GitHub Actions**: CI workflow builds and tests the Go binary, builds and pushes the Docker image to ECR, and triggers a Terraform apply or ECS service update on merge to `main`.

## ECS Deployment Pattern

The Dockerfile should use a multi-stage build: compile the Go binary in a `golang` builder stage, then copy only the binary into a minimal final image (e.g., `gcr.io/distroless/static` or `alpine`). The ECS task definition references the ECR image URI, which the GitHub Actions workflow updates on each deploy.
