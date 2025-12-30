# セッション管理DB（DynamoDB）

## このドキュメントについて

**対象読者**: フロントエンド開発者（BFF実装者）、インフラ担当者

**目的**:
このドキュメントは、DynamoDB を使ったセッション管理の仕様を理解するためのものです。
テーブル構造、アクセスパターン、セキュリティ考慮事項を把握し、セッション管理の実装時の参照とします。

**関連ドキュメント**:

- 認証フロー: [../flow/02_login.md](../flow/02_login.md)、[../flow/03_logout.md](../flow/03_logout.md)
- フロントエンドスタック: [../stack/front_stack.md](../stack/front_stack.md)
- 用語定義: [../ubiquitous.md](../ubiquitous.md)

## セッション管理

| テーブル名 | 用途 | アクセスパターン |
| - | - | - |
| sessions | ログインセッションの管理。Cognitoトークンとユーザー情報を保存 | session_idによる取得（GetItem）、期限切れ自動削除（TTL） |

## テーブル構造

### sessions

| 属性名 | データ型 | キー | 説明 |
| - | - | - | - |
| session_id | String | HASH（パーティションキー） | セッション識別子（UUID v4） |
| cognito_sub | String | - | Cognito User Sub |
| access_token | String | - | Cognitoアクセストークン |
| id_token | String | - | Cognito IDトークン |
| refresh_token | String | - | Cognitoリフレッシュトークン |
| email | String | - | ユーザーのメールアドレス |
| name | String | - | ユーザー名 |
| expires_at | Number | TTL属性 | セッション有効期限（UNIX timestamp） |
| created_at | Number | - | セッション作成日時（UNIX timestamp） |

## アクセスパターン

### 1. セッション作成（ログイン時）

- **操作**: PutItem
- **キー**: session_id（新規UUID v4）
- **属性**: cognito_sub, access_token, id_token, refresh_token, email, name, expires_at, created_at
- **TTL**: expires_at（24時間後のUNIX timestamp）

### 2. セッション取得（API呼び出し時）

- **操作**: GetItem
- **キー**: session_id（Cookieから取得）
- **用途**: アクセストークンの取得とバリデーション

### 3. セッション更新（トークンリフレッシュ時）

- **操作**: UpdateItem
- **キー**: session_id
- **更新属性**: access_token, id_token, expires_at

### 4. セッション削除（ログアウト時）

- **操作**: DeleteItem
- **キー**: session_id

### 5. 期限切れセッションの自動削除

- **操作**: TTL（自動）
- **条件**: expires_atが現在時刻を過ぎたアイテム
- **削除タイミング**: 期限切れ後、最大48時間以内

## インデックス戦略

パーティションキー（session_id）のみで十分なため、GSI（グローバルセカンダリインデックス）は不要。

## キャパシティモード

- **モード**: オンデマンド
- **理由**: アクセスパターンが予測困難、小規模アプリケーションのためコスト効率が良い

## セキュリティ考慮事項

### 暗号化

- DynamoDB暗号化（保存時暗号化）を有効化
- AWS管理キー（aws/dynamodb）を使用

### アクセス制御

- Next.js BFF層のIAMロールのみがアクセス可能
- アクションを制限（GetItem、PutItem、UpdateItem、DeleteItemのみ許可）

### トークン保護

- アクセストークン・リフレッシュトークンはDynamoDBに保存
- Cookieにはsession_idのみ保存（トークン情報は含まない）
