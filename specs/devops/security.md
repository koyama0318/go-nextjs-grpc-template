# セキュリティ

## シークレット管理

### 環境変数

| 変数名 | 格納場所 | 用途 |
| - | - | - |
| DATABASE_URL | AWS Secrets Manager | PostgreSQL接続文字列 |
| COGNITO_REGION | 環境変数 | Cognitoリージョン |
| COGNITO_USER_POOL_ID | 環境変数 | Cognito User Pool ID |
| COGNITO_CLIENT_ID | 環境変数（Public） | Cognito App Client ID |
| COGNITO_CLIENT_SECRET | AWS Secrets Manager | Cognito App Client Secret |
| DYNAMODB_TABLE_NAME | 環境変数 | DynamoDBテーブル名 |
| NEXT_PUBLIC_GRPC_ENDPOINT | 環境変数（Public） | gRPCサーバーエンドポイント |

### シークレットローテーション

- データベース認証情報: 90日ごとに自動ローテーション
- Cognito App Client Secret: 手動ローテーション（必要時）

## IAMロール・ポリシー

### ECS Task Role（gRPCサーバー）

- **許可アクション**:
  - RDS: 接続権限
  - Cognito: GetUser（トークン検証）
  - CloudWatch Logs: PutLogEvents

### Next.js（Vercel/Amplify）

- **許可アクション**:
  - DynamoDB: GetItem、PutItem、UpdateItem、DeleteItem（sessionsテーブル）
  - Cognito: SignUp、InitiateAuth、ConfirmSignUp、GlobalSignOut

## ネットワークセキュリティ

### VPC構成

- **Public Subnet**: Application Load Balancer
- **Private Subnet**: ECS Fargate、RDS
- **NAT Gateway**: プライベートサブネットからのインターネットアクセス

### セキュリティグループ

| リソース | インバウンド | アウトバウンド |
| - | - | - |
| ALB SG | 443（HTTPS）、50051（gRPC over TLS） | ECS SG |
| ECS SG | ALB SGから50051 | RDS SG（5432）、インターネット（Cognito API） |
| RDS SG | ECS SGから5432 | なし |

## 脆弱性スキャン

### CI/CDパイプライン

- **npm/bun audit**: フロントエンド依存関係の脆弱性チェック
- **govulncheck**: Go依存関係の脆弱性チェック
- **Trivy**: Dockerイメージの脆弱性スキャン
- **Biome**: コード品質・セキュリティルールの検証

### 定期スキャン

- **週次**: 全依存関係の脆弱性レポート生成
- **重大度HIGH以上**: 即座に対応

## 監査ログ

### CloudTrail

- 全AWSアカウントでAPI呼び出しログを記録
- S3バケットに長期保管（1年間）
- 重要な操作（IAM変更、リソース削除）のアラート設定

### アプリケーションログ

- **ログレベル**: ERROR、WARN、INFO、DEBUG
- **構造化ログ**: JSON形式（zap）
- **保管期間**: CloudWatch Logsに30日間

## データ暗号化

### 保存時暗号化

- **RDS**: AES-256暗号化有効
- **DynamoDB**: AWS管理キー（aws/dynamodb）
- **S3（ログ保管）**: SSE-S3暗号化

### 通信暗号化

- **HTTPS**: 全HTTP通信でTLS 1.2以上
- **gRPC over TLS**: クライアント・サーバー間でmTLS（相互TLS）
- **データベース接続**: SSL/TLS接続強制

## CORS・CSRF対策

### CORS設定

- **許可オリジン**: `https://app.example.com`（本番ドメインのみ）
- **許可メソッド**: GET、POST、PUT、DELETE
- **許可ヘッダー**: Authorization、Content-Type

### CSRF対策

- Next.js App Router: 自動CSRF保護
- Cookie: `sameSite: 'lax'`、`httpOnly: true`、`secure: true`

## コンプライアンス

- **個人情報保護**: メールアドレス・名前の適切な取り扱い
- **GDPR対応**: ユーザーデータの削除リクエスト対応（論理削除）
- **ログ保管**: アクセスログの適切な保管期間設定
