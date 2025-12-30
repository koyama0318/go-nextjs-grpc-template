# backend service database

## このドキュメントについて

**対象読者**: バックエンド開発者、DB設計者

**目的**:
このドキュメントは、PostgreSQL のデータベース構造を理解するためのものです。
テーブル一覧、ER 図、リレーションを把握し、データアクセスの実装時の参照とします。

**関連ドキュメント**:

- テーブル詳細: [schema/users.md](schema/users.md)、[schema/todos.md](schema/todos.md)
- バックエンドスタック: [../stack/back_stack.md](../stack/back_stack.md)
- 用語定義: [../ubiquitous.md](../ubiquitous.md)

## 認証・ユーザー関連

| テーブル名 | 用途 | リレーション |
| - | - | - |
| [users](schema/users.md) | ユーザー情報の管理。Cognito認証されたユーザーの情報を保存 | todos（1:N） |

## Todo関連

| テーブル名 | 用途 | リレーション |
| - | - | - |
| [todos](schema/todos.md) | Todoの管理。ユーザーに紐付いたTodo項目を保存 | users（N:1、user_idで参照） |

## ER図

```mermaid
erDiagram
    users ||--o{ todos : "owns"

    users {
        bigserial id PK
        varchar cognito_sub UK "Cognito識別子"
        varchar email UK "メールアドレス"
        varchar name "ユーザー名"
        timestamp created_at "作成日時"
        timestamp updated_at "更新日時"
        timestamp deleted_at "削除日時（論理削除）"
    }

    todos {
        bigserial id PK
        bigint user_id FK "ユーザーID"
        varchar title "タイトル"
        text description "説明"
        boolean completed "完了フラグ"
        timestamp completed_at "完了日時"
        timestamp created_at "作成日時"
        timestamp updated_at "更新日時"
        timestamp deleted_at "削除日時（論理削除）"
    }
```

## リレーション詳細

- users : todos = 1 : N（1人のユーザーは複数のTodoを持つ）
- todos.user_id は users.id を参照する外部キー
- 削除は論理削除（deleted_at）を使用
