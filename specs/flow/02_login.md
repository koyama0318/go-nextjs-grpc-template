# ログインフロー

## このドキュメントについて

**対象読者**: 全開発者

**目的**:
このドキュメントは、ログイン（サインイン）の処理フローを理解するためのものです。
実装時の指針として、ステップバイステップの処理内容、セッション管理、エラーハンドリング、セキュリティ考慮事項を把握します。

**関連ドキュメント**:

- BFF API仕様: [../api/bff.md](../api/bff.md)
- ユーザー登録フロー: [01_signup.md](01_signup.md)
- ログアウトフロー: [03_logout.md](03_logout.md)
- セッション管理: [../database/dynamodb.md](../database/dynamodb.md)
- 用語定義: [../ubiquitous.md](../ubiquitous.md)

## フロー概要

メールアドレスとパスワードでCognito認証を実行し、取得したJWTトークンをDynamoDBに保存してセッションを確立します。セッションIDはhttpOnly Cookieとしてブラウザに設定されます。

## ステップ

- メールアドレスとパスワードを入力
- BFF層でCognito InitiateAuth API（USER_PASSWORD_AUTH）を呼び出し
- JWT取得（AccessToken、IdToken、RefreshToken）
- セッションIDを生成（UUID v4）
- DynamoDBにセッション情報を保存
  - session_id、cognito_sub、access_token、refresh_token、expires_at
  - TTL: 24時間
- httpOnly CookieにセッションIDを設定
  - secure: true、sameSite: 'lax'
- ダッシュボードへリダイレクト

## シーケンス図

```mermaid
sequenceDiagram
    participant User as ユーザー
    participant Browser as ブラウザ
    participant Next as Next.js BFF
    participant Cognito as AWS Cognito
    participant DynamoDB as DynamoDB

    User->>Browser: ログイン情報入力
    Browser->>Next: POST /api/auth/login<br/>{email, password}

    Next->>Cognito: InitiateAuth API<br/>USER_PASSWORD_AUTH

    alt 認証失敗
        Cognito-->>Next: NotAuthorizedException
        Next-->>Browser: 401 Unauthorized
        Browser-->>User: "認証に失敗しました"
    else 認証成功
        Cognito-->>Next: AuthenticationResult<br/>{AccessToken, IdToken, RefreshToken}

        Next->>Next: IDトークン検証
        Next->>Next: CognitoSub抽出
        Next->>Next: セッションID生成（UUID）
        Next->>DynamoDB: PutItem sessions

        Next->>Next: httpOnly Cookie設定<br/>session_id

        Next-->>Browser: 200 OK<br/>{user: {email, name}}
        Browser-->>User: ダッシュボードへ遷移
    end
```

## エラーハンドリング

| エラー | HTTPステータス | 内容 | ユーザーの対応方針 |
| - | - | - | - |
| NotAuthorizedException | 401 | パスワード誤りまたはアカウント無効 | 正しいメールアドレスとパスワードを入力、またはパスワードリセットを案内 |
| UserNotFoundException | 404 | 存在しないメールアドレス | 新規登録を案内 |
| UserNotConfirmedException | 400 | メールアドレス未確認 | 確認コードの再送信を促し、signup/confirmで確認を完了させる |
| PasswordResetRequiredException | 400 | パスワードリセットが必要 | パスワードリセットフローへ誘導 |
| TooManyRequestsException | 429 | レート制限超過 | しばらく時間をおいてから再度お試しください |

## リトライポリシー

### 自動リトライ

- DynamoDBへの書き込み失敗時: 最大3回、指数バックオフ（100ms、200ms、400ms）
- Cognito API呼び出し失敗時: リトライなし（ユーザーに再入力を促す）

## セキュリティ考慮事項

### レート制限

- ログインAPI: 5リクエスト/分/IPアドレス
- アカウントロックアウト: 同一アカウントで5回失敗すると15分間ロック

### セッション管理

- セッション有効期限: 24時間
- DynamoDB TTLで自動削除
- httpOnly Cookie使用でXSS攻撃を防止
- secure属性でHTTPS通信のみに制限

### トークン管理

- AccessToken有効期限: 1時間
- RefreshToken有効期限: 30日間
- トークンはDynamoDBに保存、Cookieには含めない
