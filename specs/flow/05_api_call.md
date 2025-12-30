# 認証済みAPI呼び出しフロー

## このドキュメントについて

**対象読者**: 全開発者

**目的**:
このドキュメントは、認証済み（セッション保持）状態でのAPI呼び出しフローを統一フォーマットで説明します。
実装時の指針として、BFF層・gRPC層の役割分担、処理手順、エラーハンドリング、セキュリティ考慮事項を明確にします。

**関連ドキュメント**:

- BFF API仕様: [../api/bff.md](../api/bff.md)
- ログインフロー: [02_login.md](02_login.md)
- トークンリフレッシュフロー: [04_token_refresh.md](04_token_refresh.md)
- 用語定義: [../ubiquitous.md](../ubiquitous.md)

## フロー概要

ブラウザからBFF経由でgRPC APIを呼び出す際の認証フローです。BFF層でセッション検証を行い、gRPC層でCognitoトークンを検証してユーザー情報をContextに注入します。

## ステップ

### BFF層の処理

- Cookieからsession_idを取得
- DynamoDBからセッション情報を取得
- AccessTokenの有効期限をチェック
  - 期限切れの場合はトークンリフレッシュフロー実行
- gRPC呼び出し時にAuthorizationヘッダーにAccessTokenを設定

### gRPC層の処理

- 認証インターセプターでAuthorizationヘッダーからトークンを抽出
- Cognito GetUser APIでトークン検証
- CognitoSubとEmailをContextに注入
- Use Caseで処理実行
- PostgreSQLからデータ取得
- レスポンス返却

## シーケンス図

```mermaid
sequenceDiagram
    participant Browser as ブラウザ
    participant Next as Next.js BFF
    participant DynamoDB as DynamoDB
    participant GRPC as Go gRPC
    participant AuthMW as 認証インターセプター
    participant Cognito as AWS Cognito
    participant UseCase as Use Case
    participant DB as PostgreSQL

    Browser->>Next: GET /api/me
    Note over Browser,Next: Cookie: session_id

    Next->>Next: Cookieからsession_id取得
    Next->>DynamoDB: GetItem sessions

    alt セッション無効
        DynamoDB-->>Next: Item not found
        Next-->>Browser: 401 Unauthorized
    else セッション有効
        DynamoDB-->>Next: Session data<br/>{access_token}

        Next->>GRPC: GetUser RPC
        Note over Next,GRPC: Authorization: Bearer {access_token}

        GRPC->>AuthMW: インターセプター起動
        AuthMW->>AuthMW: トークン抽出
        AuthMW->>Cognito: GetUser API

        alt トークン無効
            Cognito-->>AuthMW: NotAuthorizedException
            AuthMW-->>GRPC: Unauthenticated Error
            GRPC-->>Next: gRPC Error: Code 16
            Next-->>Browser: 401 Unauthorized
        else トークン有効
            Cognito-->>AuthMW: User Attributes<br/>{sub, email}
            AuthMW->>AuthMW: Context注入<br/>cognito_sub

            AuthMW->>UseCase: 処理継続
            UseCase->>DB: SELECT user
            DB-->>UseCase: User data
            UseCase-->>GRPC: User Response

            GRPC-->>Next: gRPC Response
            Next-->>Browser: 200 OK<br/>{user}
        end
    end
```

## エラーハンドリング

| エラー | HTTPステータス | 内容 | ユーザーの対応方針 |
| - | - | - | - |
| SessionExpired | 401 | DynamoDBセッションの有効期限切れ | 再ログインを促す |
| InvalidToken | 401 | CognitoトークンがCognitoで無効と判定 | セッション削除して再ログイン |
| UNAUTHENTICATED | 401 | gRPCインターセプターでの認証エラー | 再ログインを促す |
| PERMISSION_DENIED | 403 | 他ユーザーのリソースへのアクセス | エラーメッセージを表示 |
| NOT_FOUND | 404 | リソースが存在しない | エラーメッセージを表示 |
| INTERNAL | 500 | サーバー内部エラー | 後ほど再試行を促す |

## リトライポリシー

### 一時的エラーのリトライ

- gRPC UNAVAILABLE: 最大3回、指数バックオフ（100ms、200ms、400ms）
- DynamoDB ThrottlingException: 最大3回、指数バックオフ

### リトライしないエラー

- UNAUTHENTICATED、PERMISSION_DENIED、NOT_FOUND、INVALID_ARGUMENT
- これらは再試行しても成功しないため、即座にエラーレスポンスを返却

## セキュリティ考慮事項

### トークン伝播

- BFFからgRPCへAccessTokenを伝播
- トークンはAuthorizationヘッダーのBearer形式で送信
- gRPC通信はTLS暗号化

### 認証レイヤーの分離

- BFF層: セッション管理とトークン取得
- gRPC層: トークン検証とユーザー情報抽出
- 各層で独立した認証チェック実行

### Context注入

- 認証情報をgRPC Contextに注入
- Use Case層では認証済みユーザー情報を使用
- 認証情報の改ざん防止
