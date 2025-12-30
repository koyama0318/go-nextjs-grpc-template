# usersテーブル

**用途**: AWS Cognitoと連携したユーザー情報管理

## テーブル定義

| カラム名 | データ型 | 制約 | NULL許可 | 既定値 | インデックス | 説明 | 例値 |
| - | - | - | - | - | - | - | - |
| id | BIGSERIAL | PRIMARY KEY | NO | AUTO INCREMENT | YES (PK) | 内部識別子 | 1 |
| cognito_sub | VARCHAR(255) | NOT NULL, UNIQUE | NO | - | YES (UNIQUE) | Cognito User Sub | us-east-1:12345678-1234-1234-1234-123456789012 |
| email | VARCHAR(255) | NOT NULL, UNIQUE | NO | - | YES (UNIQUE) | メールアドレス | <user@example.com> |
| name | VARCHAR(100) | NOT NULL | NO | - | NO | ユーザー名 | 山田太郎 |
| created_at | TIMESTAMP | NOT NULL | NO | CURRENT_TIMESTAMP | NO | 作成日時 | 2025-01-15 10:30:00 |
| updated_at | TIMESTAMP | NOT NULL | NO | CURRENT_TIMESTAMP | NO | 更新日時 | 2025-01-15 10:30:00 |
| deleted_at | TIMESTAMP | - | YES | NULL | YES | 論理削除日時 | NULL または 2025-01-20 15:45:00 |

## SQL定義

```sql
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    cognito_sub VARCHAR(255) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

CREATE UNIQUE INDEX idx_users_cognito_sub ON users(cognito_sub);
CREATE UNIQUE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_deleted_at ON users(deleted_at);
```
