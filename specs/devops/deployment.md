# デプロイメント

## 環境構成

| 環境 | 用途 | URL |
| - | - | - |
| development | ローカル開発環境 | localhost:3000（Next.js）、localhost:50051（gRPC） |
| staging | 検証環境 | staging.example.com |
| production | 本番環境 | app.example.com |

## CI/CDパイプライン

### フロントエンド・BFF（Next.js）

1. **ビルド**
   - Bunでの依存関係インストール
   - Next.jsビルド（App Router、Server Components）
   - 環境変数の埋め込み

2. **テスト**
   - ユニットテスト（Vitest）
   - E2Eテスト（Playwright）
   - Biomeによるリント・フォーマットチェック

3. **セキュリティスキャン**
   - 依存関係の脆弱性チェック（bun audit）
   - SAST（静的解析）

4. **デプロイ**
   - Vercel または AWS Amplify へデプロイ
   - 環境変数の注入（Cognito設定、gRPCエンドポイント等）

### バックエンド（Go gRPC）

1. **ビルド**
   - Goモジュールのダウンロード
   - バイナリビルド
   - Protocol Buffers コード生成（buf generate）

2. **テスト**
   - ユニットテスト（go test）
   - インテグレーションテスト
   - カバレッジレポート

3. **セキュリティスキャン**
   - 依存関係の脆弱性チェック（govulncheck）
   - Dockerイメージスキャン（Trivy）

4. **コンテナ化**
   - マルチステージDockerビルド
   - 最小イメージ（alpine または distroless）

5. **デプロイ**
   - AWS ECS（Fargate）へデプロイ
   - ローリングアップデート戦略
   - ヘルスチェック（gRPC Health Check Protocol）

## デプロイ戦略

- **Blue-Green デプロイ**: 本番環境での無停止デプロイ
- **ロールバック**: 前バージョンへの即座の切り戻し可能
- **カナリアリリース**: 一部トラフィックで新バージョンを検証
