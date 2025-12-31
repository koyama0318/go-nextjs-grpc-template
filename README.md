# go-nextjs-grpc-template

- A full‑stack starter designed to quickly bootstrap new products and PoCs.
- Emphasizes a clean separation between API and Web/BFF for scalability and maintainability.
- Ships with documentation (specs, flows, screen ideas) to support team alignment and onboarding.

## Highlights

- Clear separation of concerns with a simple structure
- Start small and scale gradually
- Documentation‑first approach (specs, architecture, flows, screen references included)
- Minimal setup for basic sanity checks
- A project skeleton that looks ahead from local to production

## Directory overview

- `api/`: API service
- `web/`: Web app (including BFF)
- `proto/`: grpc interface definitions
- `specs/`: Specs, architecture, flows, and screen references

## Quick Start

### 0. Prerequisites

Install golang-migrate on your local machine:

```bash
# macOS
brew install golang-migrate

# Linux
curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.0/migrate.linux-amd64.tar.gz | tar xvz
sudo mv migrate /usr/local/bin/

# Windows
choco install migrate
```

### 1. Initial Setup (First Time)

```bash
# Build Docker images
make build

# Run migrations (prepares database volume)
make migrate

# Start services
make api
make web
```

### 2. Daily Development

```bash
# Start services (database volume is already prepared)
make api
make web

# Run migrations only when needed:
# - After pulling schema changes from git
# - After creating new migrations
# Note: make migrate will prepare the volume and stop the container
make migrate
```

### 3. Access Application

- **Web**: <http://localhost:3000>
- **API**: gRPC on port 50051
- **PostgreSQL**: localhost:5432

### 4. Development Commands

```bash
# Generate Protocol Buffers
make proto

# Run linting
make lint

# Stop services
make down

# Clean up everything
make clean-all
```

## Architecture diagram

The diagram shows container-to-container communication between the Next.js BFF and the Go API, deployed on AWS.

```mermaid
flowchart LR
  user["User Browser"]
  alb["ALB"]
  next["Next.js BFF (ECS Service/Task)"]
  api["Go API (ECS Service/Task)"]
  rds["RDS"]
  cognito["Cognito"]
  dynamodb["DynamoDB (Session)"]

  user --> alb
  alb --> next
  next --> api
  next --> cognito
  next --> dynamodb
  api --> rds

  subgraph AWS
    subgraph VPC
      alb
      next
      api
      rds
    end
    dynamodb
    cognito
  end
```
