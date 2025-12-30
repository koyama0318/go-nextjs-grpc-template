# トークンリフレッシュフロー

## このドキュメントについて

**対象読者**: 全開発者

**目的**:
このドキュメントは、トークンリフレッシュ（Refresh Token を用いた再認証）の処理フローを統一フォーマットで説明します。
実装時の指針として、処理手順、エラーハンドリング、セキュリティ考慮事項を明確にします。

**関連ドキュメント**:

- BFF API仕様: [../api/bff.md](../api/bff.md)
- ログインフロー: [02_login.md](02_login.md)
- 認証済みAPI呼び出しフロー: [05_api_call.md](05_api_call.md)
- 用語定義: [../ubiquitous.md](../ubiquitous.md)

## フロー概要

AccessTokenの有効期限が切れる前に、RefreshTokenを使用して新しいAccessTokenとIdTokenを取得し、セッション情報を更新します。ユーザーには透過的に処理されます。

## ステップ

- API呼び出し時にAccessTokenの有効期限をチェック
  - JWTのexpクレームを確認
  - 有効期限切れまたは5分以内に期限切れの場合リフレッシュ
- DynamoDBからセッション情報を取得
- Cognito InitiateAuth API（REFRESH_TOKEN_AUTH）で新トークン取得
- DynamoDBのセッション情報を更新
  - 新AccessToken、新IdToken、新expires_atを保存
- 元のAPI処理を継続

## シーケンス図

```mermaid
sequenceDiagram
    participant Browser as ブラウザ
    participant Next as Next.js BFF
    participant DynamoDB as DynamoDB
    participant Cognito as AWS Cognito

    Note over Browser,Next: AccessTokenの有効期限切れ検知

    Browser->>Next: API呼び出し
    Next->>DynamoDB: GetItem sessions
    DynamoDB-->>Next: Session data

    Next->>Next: AccessToken有効期限チェック

    alt 有効期限切れ
        Next->>Cognito: InitiateAuth API<br/>REFRESH_TOKEN_AUTH

        alt RefreshToken無効
            Cognito-->>Next: NotAuthorizedException
            Next->>DynamoDB: DeleteItem sessions
            Next-->>Browser: 401 Unauthorized
        else RefreshToken有効
            Cognito-->>Next: 新AccessToken, 新IdToken

            Next->>DynamoDB: UpdateItem<br/>新トークン保存

            Next->>Next: 元のAPI処理継続
            Next-->>Browser: 200 OK
        end
    else 有効期限内
        Next-->>Browser: 200 OK
    end
```

## エラーハンドリング

| エラー | HTTPステータス | 内容 | ユーザーの対応方針 |
| - | - | - | - |
| NotAuthorizedException | 401 | RefreshTokenが無効または期限切れ | セッション削除して再ログインを促す |
| DynamoDBUpdateError | 500 | セッション更新失敗 | 古いトークンのまま処理継続、次回リクエストで再試行 |

## リトライポリシー

### トークンリフレッシュ失敗時

- RefreshToken無効の場合: リトライせず、セッション削除して再認証を要求
- DynamoDB更新失敗の場合: 最大3回リトライ、指数バックオフ

### 同時リクエストの制御

- 同一セッションで複数のリフレッシュが同時実行されないよう、リフレッシュ中はフラグを立てて他のリクエストは待機

## セキュリティ考慮事項

### トークン有効期限

- AccessToken: 1時間
- RefreshToken: 30日間
- 有効期限5分前に自動リフレッシュでシームレスな体験

### トークンローテーション

- リフレッシュ時に新しいAccessTokenとIdTokenを発行
- 古いトークンは即座に無効化
