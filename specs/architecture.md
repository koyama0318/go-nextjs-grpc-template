# アーキテクチャ概要

## このドキュメントについて

**対象読者**:  
全開発者（特に新規参画者）

**目的**:  
このドキュメントは、システム全体のアーキテクチャと設計思想を理解するための最初のドキュメントです。
システムの構成要素、各層の責務、技術選定の理由、インフラ構成を把握できます。

**関連ドキュメント**:

- 技術スタックの詳細: [stack/front_stack.md](stack/front_stack.md)、[stack/back_stack.md](stack/back_stack.md)
- インフラの詳細: [devops/infrastructure.md](devops/infrastructure.md)
- 用語の定義: [ubiquitous.md](ubiquitous.md)

## システム構成

本システムは、Next.js（フロントエンド + BFF）とGo（gRPCサーバー）の2つのコンテナで構成される、AWS Cognitoを用いた認証機能を持つモダンなWebアプリケーションです。バックエンドとの通信にはgRPCを採用し、型安全で高速な通信を実現しています。

### システムの特徴

本アーキテクチャは、マイクロサービス指向の設計思想に基づいており、以下の特徴を持ちます：

- **スケーラビリティ**: 各コンテナは独立してスケール可能
- **型安全性**: Protocol BuffersとTypeScriptによるエンドツーエンドの型保証
- **高パフォーマンス**: gRPC HTTP/2による効率的な通信
- **マネージド認証**: AWS Cognitoによる堅牢な認証基盤
- **クリーンアーキテクチャ**: ドメイン駆動設計による保守性の高い設計

## アーキテクチャ図

```mermaid
graph TB
    subgraph "クライアント層"
        Browser[Webブラウザ]
    end

    subgraph "Next.jsコンテナ"
        NextJS[Next.js App Router]
        BFF[BFF API Routes]
        ConnectRPC[Connect-RPC Client]
        CognitoSDK[Cognito SDK]
    end

    subgraph "Goコンテナ"
        GRPCServer[gRPC Server]
        AuthMiddleware[認証ミドルウェア]
        UseCases[Use Cases]
        Domain[Domain Layer]
        Repository[Repository]
    end

    subgraph "AWS Services"
        Cognito[AWS Cognito]
    end

    subgraph "データ層"
        PostgreSQL[(PostgreSQL)]
        DynamoDB[(DynamoDB<br/>セッション)]
    end

    Browser -->|HTTPS| NextJS
    NextJS -->|内部API| BFF
    BFF -->|gRPC/HTTP2| GRPCServer
    BFF -->|認証| CognitoSDK
    CognitoSDK <-->|認証API| Cognito
    BFF <-->|セッション管理| DynamoDB

    GRPCServer --> AuthMiddleware
    AuthMiddleware -->|トークン検証| Cognito
    AuthMiddleware --> UseCases
    UseCases --> Domain
    Domain --> Repository
    Repository --> PostgreSQL

    style NextJS fill:#61DAFB
    style GRPCServer fill:#00ADD8
    style Cognito fill:#FF9900
    style PostgreSQL fill:#336791
    style DynamoDB fill:#4053D6
```

## 設計思想

本システムは以下の設計思想に基づいて構築されています：

- **フロントエンド**
  - **SSR（Server Side Rendering）**: Next.js App Routerによるサーバーサイドレンダリング、高速な初期表示とSEO最適化を実現
  - **BFF（Backend For Frontend）**: クライアント最適化されたAPI層、認証情報の安全な管理、gRPCエラーのHTTP変換、複数のバックエンド呼び出しの集約

- **バックエンド**
  - **DDD（ドメイン駆動設計）**: ビジネスロジックのインフラからの独立、Value Objectによるバリデーションのカプセル化、高いテスタビリティ
  - **クリーンアーキテクチャ**: レイヤー分離による保守性向上、リポジトリパターンによるデータアクセスの抽象化、Feature-Based構成による変更の局所化

- **通信**
  - **gRPC**: HTTP/2による高速バイナリ通信、Protocol Buffersによるエンドツーエンドの型安全性、双方向ストリーミング対応

## インフラ構成

### AWSサービス一覧

#### コンピューティング

- ECS Fargate Spot (Next.js): 0.25vCPU/0.5GB、BFFとして動作
- ECS Fargate Spot (Go API): 0.25vCPU/0.5GB、APIサーバーとして動作

#### ネットワーク

- ALB: ブラウザからNext.jsへのHTTPS接続、SSL終端
- VPC: プライベートネットワーク環境
- パブリックサブネット: ALB、Next.js ECS配置用
- プライベートサブネット: Go API ECS配置用（外部非公開）
- セキュリティグループ: 各リソースのアクセス制御

#### サービス検出

- AWS Cloud Map (Service Discovery): VPC内でGo APIの名前解決（例: go-api.local）

#### その他

- Route 53 (オプション): 独自ドメイン用DNS
- ACM: SSL証明書管理

### 構成図

```mermaid
graph TB
    Browser[ブラウザ]
    ALB[Application Load Balancer<br/>HTTPS終端]
    NextJS[Next.js BFF<br/>ECS Fargate Spot<br/>パブリックサブネット]
    GoAPI[Go API<br/>ECS Fargate Spot<br/>プライベートサブネット]
    SD[Service Discovery<br/>AWS Cloud Map<br/>go-api.local]
    
    Browser -->|HTTPS| ALB
    ALB -->|HTTP| NextJS
    NextJS -->|HTTP<br/>VPC内部通信| SD
    SD -->|名前解決| GoAPI
    
    subgraph VPC
        subgraph Public Subnet
            ALB
            NextJS
        end
        subgraph Private Subnet
            GoAPI
            SD
        end
    end
    
    style Browser fill:#e1f5ff
    style ALB fill:#ff9800
    style NextJS fill:#4caf50
    style GoAPI fill:#2196f3
    style SD fill:#9c27b0
```
