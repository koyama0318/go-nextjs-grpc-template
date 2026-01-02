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

### 4. Environment Variables

#### BFF (Next.js)

Copy the example file and configure:
```bash
cp web/.env.example web/.env.local
```

See `web/.env.example` for all available options. Key variables:
- `USE_COGNITO_MOCK=true` - Use mock authentication (development)
- `NEXTAUTH_SECRET` - NextAuth session encryption key
- `SERVICE_TOKEN_SECRET` - Service Token signing key (must match API)

#### API (Go)

Create `.env` file in the `api` directory:
```bash
# Service Token (must match BFF's SERVICE_TOKEN_SECRET)
SERVICE_TOKEN_SECRET=service-token-secret-key-for-development

# Database
DB_HOST=db
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=sorosoro
DB_SSLMODE=disable

# gRPC
GRPC_PORT=50051
```

### 5. Development Commands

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

## Authentication Architecture

This project uses **NextAuth** for authentication with a **Service Token** pattern for BFF-to-API communication.

### Design Pattern

```
[Browser]
  ↓ Cookie (NextAuth Session)
[Next.js App Router]
  └─ NextAuth (Cognito OAuth / Mock Credentials)
       ↓
    Authenticated Session
       ↓
[Next.js API Route]
  ↓ Service Token (Internal JWT)
[Go gRPC Server]
```

### Key Components

1. **NextAuth** (BFF Layer)
   - Handles authentication via Cognito OAuth (production) or Mock Credentials (development)
   - Manages session cookies (HttpOnly, Secure, SameSite=Lax)
   - Completely encapsulates IdP dependencies

2. **Service Token** (BFF ↔ API)
   - Internal JWT for BFF-to-API communication
   - Issuer: `sorosoro-bff`
   - Audience: `sorosoro-api`
   - Algorithm: HS256
   - Expiry: 1 hour
   - **Important**: API layer is completely independent of Cognito

3. **Authentication Flow**
   ```
   1. User logs in via NextAuth
   2. NextAuth creates session (Cookie)
   3. BFF API route validates session
   4. BFF generates Service Token
   5. gRPC call with Service Token
   6. Go API validates Service Token (Issuer/Audience)
   ```

### Development vs Production

#### Development (Mock Mode)
```bash
# BFF (.env.local)
USE_COGNITO_MOCK=true
NEXTAUTH_URL=http://localhost:3000
NEXTAUTH_SECRET=your-nextauth-secret-key-for-development
SERVICE_TOKEN_SECRET=service-token-secret-key-for-development
```

Uses **NextAuth Credentials Provider** with in-memory mock store:
- No AWS infrastructure required
- Signup/Login handled by mock implementation
- Perfect for local development

#### Production (Cognito OAuth)
```bash
# BFF (.env.production)
USE_COGNITO_MOCK=false
COGNITO_CLIENT_ID=xxxxxxxxxxxxxxxxxxxxxxxxxx
COGNITO_CLIENT_SECRET=xxxxxxxxxxxxxxxxxxxxxxxxxx
COGNITO_ISSUER=https://cognito-idp.ap-northeast-1.amazonaws.com/ap-northeast-1_xxxxxxxxx
NEXTAUTH_URL=https://your-production-domain.com
NEXTAUTH_SECRET=your-production-secret
SERVICE_TOKEN_SECRET=your-production-service-token-secret
```

Switches to **NextAuth Cognito Provider**:
- OAuth 2.0 / OIDC flow
- Managed by AWS Cognito
- Service Token generation logic remains unchanged

### Benefits

- **Separation of Concerns**: NextAuth handles authentication, Cognito is a replaceable provider
- **IdP Independence**: API layer never knows about Cognito
- **Easy Migration**: Switch IdP by changing NextAuth provider only
- **Security**: Issuer/Audience validation, short-lived tokens, HttpOnly cookies
- **Testability**: Mock provider for development
