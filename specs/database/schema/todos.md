# todosテーブル

**用途**: Todoアイテムの管理

## テーブル定義

| カラム名 | データ型 | 制約 | NULL許可 | 既定値 | インデックス | 説明 | 例値 |
| - | - | - | - | - | - | - | - |
| id | BIGSERIAL | PRIMARY KEY | NO | AUTO INCREMENT | YES (PK) | TodoID | 1 |
| user_id | BIGINT | NOT NULL, FK | NO | - | YES | ユーザーID | 1 |
| title | VARCHAR(200) | NOT NULL | NO | - | NO | タイトル | 買い物リストを作成する |
| description | TEXT | - | YES | NULL | NO | 詳細説明 | スーパーで野菜と肉を買う |
| completed | BOOLEAN | NOT NULL | NO | false | YES (複合) | 完了フラグ | false |
| completed_at | TIMESTAMP | - | YES | NULL | NO | 完了日時 | NULL または 2025-01-15 14:30:00 |
| created_at | TIMESTAMP | NOT NULL | NO | CURRENT_TIMESTAMP | YES (複合) | 作成日時 | 2025-01-15 10:00:00 |
| updated_at | TIMESTAMP | NOT NULL | NO | CURRENT_TIMESTAMP | NO | 更新日時 | 2025-01-15 10:00:00 |
| deleted_at | TIMESTAMP | - | YES | NULL | NO | 論理削除日時 | NULL または 2025-01-20 15:00:00 |

## SQL定義

```sql
CREATE TABLE todos (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    completed BOOLEAN DEFAULT false,
    completed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_todos_user_id ON todos(user_id);
CREATE INDEX idx_todos_user_completed ON todos(user_id, completed, created_at);
```
