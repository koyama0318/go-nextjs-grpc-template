# 技術スタック（バックエンド）

## このドキュメントについて

**対象読者**: バックエンド開発者、アーキテクト

**目的**:
このドキュメントは、バックエンドの技術選定理由、設計思想、プロジェクト構成を理解するためのものです。
新しい機能を実装する際に、どのディレクトリにどのようなコードを配置すべきかの指針となります。

**関連ドキュメント**:

- システム全体像: [../architecture.md](../architecture.md)
- フロントエンドスタック: [front_stack.md](front_stack.md)
- API仕様: [../api/grpc.md](../api/grpc.md)
- データベース: [../database/rdb.md](../database/rdb.md)

## 設計思想

### Feature-Based Organization

各Use Caseは独立したディレクトリで管理されます：

- usecase.go: ビジネスロジックの実装
- dto.go: データ転送オブジェクト（Input/Output）
- adapter.go: gRPCハンドラー（Protocol Buffers ⇔ DTO変換）

この構成により、機能追加時の影響範囲が明確になり、保守性が向上します。

### Value Object Pattern

ドメイン層では、値オブジェクトを活用してバリデーションをカプセル化します。Email、Name、CognitoSub、Title、Description等の値オブジェクトを定義し、それぞれのビジネスルールとバリデーションをカプセル化することで、ドメインロジックの独立性とテスタビリティを高めます。

### Repository Pattern

データアクセスを抽象化し、テスタビリティを向上させます。ドメイン層でリポジトリインターフェースを定義し、インフラストラクチャ層でsqlcで生成されたクエリを使った実装を提供することで、ドメイン層とデータベースの実装詳細を分離します。

### Protocol Buffers

- internal/infrastructure/protogen/: bufで生成されたGoコード

bufツールにより、Protocol BuffersからGoのgRPCサーバーコードを自動生成し、フロントエンドとバックエンド間の型安全な通信を実現します。

## 技術スタック

- 言語
  - [Go](https://go.dev) 1.21+: ネイティブコンパイルによる高速実行、goroutineによる並行処理、強力な標準ライブラリ、gRPCとの高い親和性

- gRPCフレームワーク
  - [google.golang.org/grpc](https://pkg.go.dev/google.golang.org/grpc): Go用公式gRPC実装、インターセプターサポート、双方向ストリーミング、効率的なコネクションプーリング
  - [google.golang.org/protobuf](https://pkg.go.dev/google.golang.org/protobuf): Protocol Buffersランタイム、メッセージのシリアライズ/デシリアライズ、Well-Known Types（Timestamp、Duration等）
  - [buf](https://buf.build): Protocol Buffers管理ツール、スキーマ管理とコード生成、Linting、Breaking Change検出

- データベース
  - [sqlc](https://sqlc.dev): SQLからGoコードを生成、型安全なクエリ、database/sql互換、軽量で高速
  - [github.com/lib/pq](https://github.com/lib/pq): PostgreSQL用ドライバー、database/sql互換、配列型サポート、JSONB対応
  - [golang-migrate/migrate](https://github.com/golang-migrate/migrate): データベースマイグレーションツール、バージョン管理、up/down対応

- 認証・バリデーション
  - [github.com/aws/aws-sdk-go-v2](https://github.com/aws/aws-sdk-go-v2): AWS SDK v2、Cognito認証のトークン検証、モジュラー設計、Context対応
  - [github.com/golang-jwt/jwt](https://github.com/golang-jwt/jwt): JWT処理、クレーム管理、署名アルゴリズム（RS256、HS256等）

- 設定・ログ
  - [github.com/spf13/viper](https://github.com/spf13/viper): 設定管理、YAML・JSON・環境変数の読み込み、ライブリロード
  - [go.uber.org/zap](https://github.com/uber-go/zap): 構造化ロギング、JSON形式のログ出力、高性能、レベル管理
  - [github.com/joho/godotenv](https://github.com/joho/godotenv): .envファイルの自動読み込み、開発環境向け設定管理

- ユーティリティ
  - [github.com/google/uuid](https://github.com/google/uuid): UUID v4の生成、文字列変換

## ディレクトリ構成

```txt
api/
├── cmd/
│   └── server/                # エントリーポイント
│
├── internal/
│   ├── domain/                # ドメイン層
│   │   ├── users/
│   │   └── todos/
│   │
│   ├── features/              # アプリケーション層（Use Cases）
│   │   ├── users/
│   │   │   └── register/     # ユーザー検索or作成機能
│   |   |       ├── adapter.go
│   |   |       └── usecase.go
│   │   └── todos/
│   │       ├── create/       # Todo作成機能
│   │       ├── list/         # Todo一覧取得機能
│   │       └── complete/     # Todo完了機能
│   │
│   └── infrastructure/        # インフラストラクチャ層
│       ├── database/         # DB接続管理
│       ├── repository/       # リポジトリ実装
│       ├── sqlc/             # sqlcで生成されたコード
│       ├── middleware/       # 認証ミドルウェア
│       ├── interceptor/      # バリデーションインターセプター
│       └── protogen/         # 生成されたgRPCコード
│
├── sqlc/                      # sqlc設定とクエリ
│   ├── queries/              # SQLクエリファイル
│   └── schema/               # DDLファイル
│
├── migrations/                # データベースマイグレーション
│
└── test/                      # E2Eテスト
    ├── scenario/             # テストシナリオ
    ├── internal/             # テストヘルパー
    └── testutil/             # テストユーティリティ
```
