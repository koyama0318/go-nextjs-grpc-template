# BFF API

## このドキュメントについて

**対象読者**: フロントエンド開発者、API実装者

**目的**:
このドキュメントは、Next.js BFF 層が提供する HTTP API の仕様を定義します。
フロントエンドから呼び出す REST API のエンドポイント、リクエスト/レスポンス、エラーハンドリングを理解します。

**関連ドキュメント**:

- gRPC API仕様: [grpc.md](grpc.md)（BFF が内部的に呼び出す API）
- フロントエンドスタック: [../stack/front_stack.md](../stack/front_stack.md)
- 処理フロー: [../flow/](../flow/)
- 用語定義: [../ubiquitous.md](../ubiquitous.md)

## Health

| エンドポイント | 概要 | エラー |
| ----------- | ---------------- | -------- |
| GET /api/health | gRPC Health/Check を呼び出し、サービス稼働状態を返却。 | 500: サーバーエラー |

> 備考: 現在の実装ではヘルスチェックのみ提供しています。今後、認証・ユーザー・Todo 関連 API を順次追加予定です。

## 将来追加予定（計画）

- Auth
  - POST /api/auth/signup
  - POST /api/auth/signup/confirm
  - POST /api/auth/login
  - POST /api/auth/logout
  - GET /api/auth/session

- User
  - GET /api/me

- Todo
  - POST /api/todos
  - GET /api/todos
  - PUT /api/todos/:id
  - POST /api/todos/:id/complete
  - DELETE /api/todos/:id
