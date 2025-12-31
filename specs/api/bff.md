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

## Auth

| エンドポイント | 概要 | エラー |
| ----------- | ---------------- | -------- |
| POST /api/auth/signup | email・password・nameを受け取りCognito SignUpを実行、確認コードをメール送信。認証不要 | 400: バリデーションエラー<br>409: メールアドレス重複<br>500: サーバーエラー |
| POST /api/auth/signup/confirm | email・codeを受け取りCognito ConfirmSignUpでメールアドレス確認。認証不要 | 400: 確認コード不正<br>404: ユーザーが存在しない<br>500: サーバーエラー |
| POST /api/auth/login | email・passwordを受け取りCognito InitiateAuthで認証、DynamoDBにセッション保存しCookie（session_id）を設定。認証不要 | 400: バリデーションエラー<br>401: 認証失敗<br>500: サーバーエラー |
| POST /api/auth/logout | Cognito GlobalSignOutでトークン無効化、DynamoDBのセッション削除、Cookie削除。認証必須 | 401: 未認証<br>500: サーバーエラー |
| GET /api/auth/session | DynamoDBからセッション取得し認証状態とユーザー情報を返却。認証必須 | 401: セッション無効 |

## User

| エンドポイント | 概要 | エラー |
| ----------- | ---------------- | -------- |
| GET /api/me | gRPC GetUserでユーザー情報を取得して返却。認証必須 | 401: 未認証<br>404: ユーザーが存在しない<br>500: サーバーエラー |

## Todo

| エンドポイント | 概要 | エラー |
| ----------- | ---------------- | -------- |
| POST /api/todos | title・descriptionを受け取りgRPC CreateTodoで作成して返却。認証必須 | 400: バリデーションエラー<br>401: 未認証<br>500: サーバーエラー |
| GET /api/todos | クエリパラメータ（include_completed・limit・offset）でgRPC ListTodosを呼び出しTodo一覧と総数を返却。認証必須 | 401: 未認証<br>500: サーバーエラー |
| PUT /api/todos/:id | todo_id・title・descriptionを受け取りgRPC UpdateTodoで更新して返却。認証必須 | 400: バリデーションエラー<br>401: 未認証<br>403: 他ユーザーのTodo<br>404: Todoが存在しない<br>500: サーバーエラー |
| POST /api/todos/:id/complete | todo_idを受け取りgRPC CompleteTodoで完了状態にして返却。認証必須 | 401: 未認証<br>403: 他ユーザーのTodo<br>404: Todoが存在しない<br>500: サーバーエラー |
| DELETE /api/todos/:id | todo_idを受け取りgRPC DeleteTodoで論理削除。認証必須 | 401: 未認証<br>403: 他ユーザーのTodo<br>404: Todoが存在しない<br>500: サーバーエラー |
