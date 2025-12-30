# ログアウトフロー

## このドキュメントについて

**対象読者**: 全開発者

**目的**:
このドキュメントは、ログアウトの処理フローを統一フォーマットで説明します。
実装時の指針として、処理手順、エラーハンドリング、セキュリティ考慮事項を明確にします。

**関連ドキュメント**:

- BFF API仕様: [../api/bff.md](../api/bff.md)
- ログインフロー: [02_login.md](02_login.md)
- トークンリフレッシュフロー: [04_token_refresh.md](04_token_refresh.md)
- 用語定義: [../ubiquitous.md](../ubiquitous.md)

## フロー概要

ユーザーのログアウト要求を受け、Cognitoで全デバイスのトークンを無効化し、DynamoDBのセッションを削除してCookieをクリアします。

## ステップ

- Cookieからsession_idを取得
- DynamoDBからセッション情報を取得
- Cognito GlobalSignOut APIで全デバイスのトークンを無効化
- DynamoDBからセッションを削除
- Cookieを削除（maxAge: 0）
- ログインページへリダイレクト

## シーケンス図

```mermaid
sequenceDiagram
    participant User as ユーザー
    participant Browser as ブラウザ
    participant Next as Next.js BFF
    participant DynamoDB as DynamoDB
    participant Cognito as AWS Cognito

    User->>Browser: ログアウトボタン押下
    Browser->>Next: POST /api/auth/logout

    Next->>Next: session_id取得

    Next->>DynamoDB: GetItem sessions
    DynamoDB-->>Next: Session data

    Next->>Cognito: GlobalSignOut API
    Cognito-->>Next: 200 OK

    Next->>DynamoDB: DeleteItem sessions

    Next->>Next: Cookie削除

    Next-->>Browser: 200 OK
    Browser-->>User: ログインページへリダイレクト
```

## エラーハンドリング

| エラー | HTTPステータス | 内容 | ユーザーの対応方針 |
| - | - | - | - |
| SessionNotFound | 401 | セッションが存在しない | ログイン画面へリダイレクト |
| CognitoError | 500 | Cognito GlobalSignOut失敗 | セッションとCookieは削除されるため、ログイン画面へ遷移 |

## リトライポリシー

### エラー時の処理

- Cognito GlobalSignOut失敗時でも、DynamoDBセッション削除とCookie削除は実行
- ユーザーには常に成功レスポンスを返却し、ログイン画面へリダイレクト

## セキュリティ考慮事項

### グローバルサインアウト

- GlobalSignOut APIにより、全デバイスで発行されたトークンを無効化
- 他のデバイスでログイン中でも強制的にログアウト

### セッション削除の確実性

- Cognito側の処理が失敗してもセッションとCookieは必ず削除
- クライアント側に認証情報が残らないことを保証
