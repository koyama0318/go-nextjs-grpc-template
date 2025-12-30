# インフラストラクチャ

## AWS構成図

```txt
┌─────────────────────────────────────────────────────────┐
│ CloudFront (CDN)                                        │
└────────────────┬────────────────────────────────────────┘
                 │
        ┌────────▼────────┐
        │ Vercel/Amplify  │  Next.js (BFF)
        │                 │
        └────────┬────────┘
                 │
        ┌────────▼────────┐
        │ Application LB  │
        └────────┬────────┘
                 │
        ┌────────▼────────┐
        │ ECS (Fargate)   │  Go gRPC Server
        └────┬────────┬───┘
             │        │
    ┌────────▼──┐  ┌─▼────────────┐
    │ RDS       │  │ DynamoDB     │
    │ PostgreSQL│  │ (sessions)   │
    └───────────┘  └──────────────┘
```

## AWSリソース一覧

### コンピューティング

| サービス | リソース | 用途 |
| - | - | - |
| ECS Fargate | gRPC Server Tasks | Go gRPCサーバーのコンテナ実行 |
| Vercel/Amplify | Next.js App | フロントエンド・BFF層のホスティング |

### データベース

| サービス | リソース | 用途 |
| - | - | - |
| RDS PostgreSQL | users, todos テーブル | ユーザー情報・Todo情報の永続化 |
| DynamoDB | sessions テーブル | セッション管理（TTL有効） |

### 認証

| サービス | リソース | 用途 |
| - | - | - |
| Cognito User Pool | ユーザー認証 | サインアップ・ログイン・トークン発行 |

### ネットワーク

| サービス | リソース | 用途 |
| - | - | - |
| VPC | Private Subnets | ECS、RDSの配置 |
| Application Load Balancer | gRPC Target Group | gRPCサーバーへのロードバランシング |
| Security Groups | ECS SG, RDS SG | ネットワークアクセス制御 |

### 監視・ログ

| サービス | リソース | 用途 |
| - | - | - |
| CloudWatch Logs | ECS Logs, RDS Logs | アプリケーションログ・DBログ |
| CloudWatch Metrics | カスタムメトリクス | パフォーマンス監視 |
| CloudWatch Alarms | エラー率、レイテンシアラート | 異常検知 |

## Infrastructure as Code

- **ツール**: AWS CDK（TypeScript） または Terraform
- **リソース管理**: 全AWSリソースをコード化
- **環境分離**: dev/staging/prod ごとにスタック分離
