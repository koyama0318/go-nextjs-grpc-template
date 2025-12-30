# ユーザー登録フロー

## このドキュメントについて

**対象読者**: 全開発者

**目的**:
このドキュメントは、ユーザー登録（サインアップ）の処理フローを理解するためのものです。
実装時の指針として、ステップバイステップの処理内容、エラーハンドリング、セキュリティ考慮事項を把握します。

**関連ドキュメント**:

- BFF API仕様: [../api/bff.md](../api/bff.md)
- ログインフロー: [02_login.md](02_login.md)
- 用語定義: [../ubiquitous.md](../ubiquitous.md)

## フロー概要

ユーザー登録は2段階のプロセスで構成されます。まずCognitoへのユーザー登録とメール送信を行い、次に確認コード入力によるアカウント有効化を実施します。

## ステップ

### サインアップ

- メールアドレス・パスワード・名前を入力
  - パスワードは8文字以上、大文字・小文字・数字・記号を含む
  - 名前は1〜100文字
- BFF層でバリデーション実行
- Cognito SignUp APIでユーザー作成（UNCONFIRMED状態）
- 6桁の確認コードをメール送信

### メールアドレス確認

- メールで受信した確認コードを入力
- Cognito ConfirmSignUp APIで検証
- ユーザー状態をCONFIRMEDに変更
- ログイン画面へ遷移

## シーケンス図

```mermaid
sequenceDiagram
    participant User as ユーザー
    participant Browser as ブラウザ
    participant Next as Next.js BFF
    participant Cognito as AWS Cognito
    participant GRPC as Go gRPC
    participant DB as PostgreSQL

    User->>Browser: サインアップフォーム入力
    Browser->>Next: POST /api/auth/signup<br/>{email, password, name}

    Next->>Cognito: SignUp API

    alt メールアドレス既存
        Cognito-->>Next: UsernameExistsException
        Next-->>Browser: 409 Conflict
        Browser-->>User: "既に登録されています"
    else 新規登録
        Cognito->>Cognito: ユーザー作成（UNCONFIRMED）
        Cognito->>User: 確認コードメール送信
        Cognito-->>Next: 200 OK
        Next-->>Browser: 201 Created
        Browser-->>User: 確認コード入力画面へ
    end

    User->>Browser: 確認コード入力
    Browser->>Next: POST /api/auth/signup/confirm<br/>{email, code}

    Next->>Cognito: ConfirmSignUp API

    alt コード不正
        Cognito-->>Next: CodeMismatchException
        Next-->>Browser: 400 Bad Request
        Browser-->>User: "コードが正しくありません"
    else コード正常
        Cognito->>Cognito: ユーザー状態をCONFIRMEDに変更
        Cognito-->>Next: 200 OK
        Next-->>Browser: 200 OK
        Browser-->>User: ログイン画面へ
    end
```

## エラーハンドリング

| エラー | HTTPステータス | 内容 | ユーザーの対応方針 |
| - | - | - | - |
| UsernameExistsException | 409 | メールアドレス重複 | ログイン画面への遷移を案内 |
| InvalidPasswordException | 400 | パスワードポリシー違反（短すぎる、複雑度不足など） | パスワードポリシー（8文字以上、大小英数字・記号含む）を表示 |
| CodeMismatchException | 400 | 確認コードが誤っている | 正しい確認コードの入力を促す、または確認コードの再送信 |
| ExpiredCodeException | 400 | 確認コードの有効期限切れ（24時間） | 確認コードの再送信を案内 |
| TooManyRequestsException | 429 | レート制限超過 | しばらく時間をおいてから再度お試しください |

## リトライポリシー

### 確認コード再送信

- ユーザーが確認コードを受信できなかった場合、ResendConfirmationCode APIで再送信可能
- 再送信回数制限: 5回/時間
- 新しい確認コードが生成され、前の確認コードは無効化される

## セキュリティ考慮事項

### レート制限

- サインアップAPI: 10リクエスト/分/IPアドレス
- 確認コードAPI: 5リクエスト/分/IPアドレス

### パスワード管理

- パスワードはフロントエンドやBFF層で保存しない
- Cognitoがセキュアにハッシュ化して保存

### メール検証の重要性

- 確認されたメールアドレスのみが有効なアカウント
- スパム登録の防止
- email_verified属性がtrueに設定される
