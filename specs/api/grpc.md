# gRPC Services

## このドキュメントについて

**対象読者**: バックエンド開発者、フロントエンド開発者、API実装者

**目的**:
このドキュメントは、Go gRPC サーバーが提供する API 仕様を定義します。
各サービスの動作、エラーハンドリング、認証要件を理解し、フロントエンド・バックエンド間の連携を円滑にします。

**関連ドキュメント**:

- BFF API仕様: [bff.md](bff.md)
- バックエンドスタック: [../stack/back_stack.md](../stack/back_stack.md)
- 処理フロー: [../flow/](../flow/)
- 用語定義: [../ubiquitous.md](../ubiquitous.md)

## Health

| エンドポイント | 概要 | エラー |
| ----------- | ---------------- | -------- |
| grpc.health.v1.Health/Check | ヘルスチェック用のエンドポイント。サービス稼働状態を返却する。 | - |
| grpc.health.v1.Health/Watch | ヘルスチェックのストリーミング。サービス稼働状態をストリームで返却する。 | - |

## User

| エンドポイント | 概要 | エラー |
| ----------- | ---------------- | -------- |
| user.v1.UserService/RegisterUser | cognito_sub・name を受け取り、ユーザーを登録（存在しなければ作成）して返却。 | 400: バリデーションエラー<br>500: サーバーエラー |

## Todo

| エンドポイント | 概要 | エラー |
| ----------- | ---------------- | -------- |
| todo.v1.TodoService/GetTodoList | user_id を指定して Todo 一覧を取得して返却。 | - |
| todo.v1.TodoService/CreateTodo | title・description を受け取り Todo を作成して返却。 | 400: バリデーションエラー |
