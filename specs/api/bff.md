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

### 認証アーキテクチャ

このプロジェクトは **NextAuth** を使用した認証システムを採用しています。

- **開発環境**: NextAuth Credentials Provider + Mock実装（`USE_COGNITO_MOCK=true`）
- **本番環境**: NextAuth Cognito Provider + AWS Cognito
- **セッション管理**: NextAuthによる自動管理（Cookie: `authjs.session-token`）
- **BFF→API通信**: Service Token（内部JWT、Issuer: `sorosoro-bff`, Audience: `sorosoro-api`）

### エンドポイント

| エンドポイント | 概要 | エラー |
| ----------- | ---------------- | -------- |
| POST /api/auth/signup | **開発環境のみ**。email・password・nameを受け取りMock Cognitoにユーザー作成、確認コード（固定: "123456"）を返却。認証不要 | 400: バリデーションエラー<br>409: メールアドレス重複<br>500: サーバーエラー |
| POST /api/auth/signup/confirm | **開発環境のみ**。email・code（"123456"）を受け取りユーザー確認、gRPC `RegisterUser`でアプリDBに登録。認証不要 | 400: 確認コード不正<br>404: ユーザーが存在しない<br>500: サーバーエラー |
| POST /api/auth/callback/credentials | NextAuth Credentials Providerのコールバック。email・passwordを受け取り認証、NextAuthセッションCookieを設定。認証不要 | 400: バリデーションエラー<br>401: 認証失敗<br>500: サーバーエラー |
| POST /api/auth/signout | NextAuthのサインアウト。セッションCookieを削除。認証必須 | 500: サーバーエラー |
| GET /api/auth/session | NextAuthセッション情報を返却。認証必須 | 401: セッション無効 |

### 認証フロー

#### 開発環境（Mock）

1. **サインアップ**
   ```
   POST /api/auth/signup
   → Mock Cognitoにユーザー作成
   → 確認コード: "123456"
   ```

2. **確認**
   ```
   POST /api/auth/signup/confirm
   → ユーザー確認
   → gRPC RegisterUser（アプリDB登録）
   ```

3. **ログイン**
   ```
   POST /api/auth/callback/credentials
   → NextAuth Credentials Provider
   → Mock Cognito認証
   → セッションCookie設定
   ```

#### 本番環境（Cognito OAuth）

1. **OAuth認証フロー**
   ```
   GET /api/auth/signin
   → Cognito Hosted UIへリダイレクト
   → ユーザーがログイン
   → コールバック: /api/auth/callback/cognito
   → NextAuthセッション作成
   ```

2. **初回ログイン時のプロビジョニング**
   - Cognito Post Confirmationトリガー（Lambda）でアプリDBに登録
   - または NextAuthコールバック内でgRPC `RegisterUser`呼び出し（冪等）

### BFF→API通信

すべての認証必須APIで、BFFは以下のフローを実行します:

```typescript
// 1. NextAuthセッション検証
const session = await auth()

// 2. Service Token生成（内部JWT）
const serviceToken = await generateServiceToken({
  sub: session.user.cognitoSub,
  email: session.user.email,
  name: session.user.name,
})

// 3. gRPC呼び出し（Service Token付与）
const client = createGrpcClient(TodoService, serviceToken)
```

**Service Token**:
- Issuer: `sorosoro-bff`
- Audience: `sorosoro-api`
- Algorithm: HS256
- 有効期限: 1時間
- **重要**: Go API層はCognitoを一切意識しない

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
