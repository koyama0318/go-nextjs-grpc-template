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

## User

| エンドポイント | 概要 | エラー |
| ----------- | ---------------- | -------- |
| user.v1.UserService/Register | CognitoSubでユーザー検索、存在しなければemail・nameで新規作成する。 | 400: バリデーションエラー<br>500: サーバーエラー |
| user.v1.UserService/GetUser | CognitoSubでユーザー情報を取得して返却。 | 401: 未認証<br>404: ユーザーが存在しない |

## Todo

| エンドポイント | 概要 | エラー |
| ----------- | ---------------- | -------- |
| todo.v1.TodoService/CreateTodo | title・descriptionを受け取りTodoを作成、認証ユーザーに紐付けて返却。 | 400: バリデーションエラー<br>401: 未認証 |
| todo.v1.TodoService/ListTodos | include_completed・limit・offsetを指定してTodo一覧と総数を取得。自分のTodoのみ | 401: 未認証 |
| todo.v1.TodoService/UpdateTodo | todo_id・title・descriptionを受け取りTodoを更新して返却。自分のTodoのみ | 401: 未認証<br>403: 他ユーザーのTodo<br>404: Todoが存在しない |
| todo.v1.TodoService/CompleteTodo | todo_idを指定してTodoを完了状態にしcompleted_atを設定して返却。自分のTodoのみ | 401: 未認証<br>403: 他ユーザーのTodo<br>404: Todoが存在しない |
| todo.v1.TodoService/DeleteTodo | todo_idを指定してTodoを論理削除（deleted_at設定）。自分のTodoのみ | 401: 未認証<br>403: 他ユーザーのTodo<br>404: Todoが存在しない |
