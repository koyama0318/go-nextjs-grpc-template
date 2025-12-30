# ユーザーアプリ画面一覧

| 画面名 | ルート | 表示項目 | API |
| - | - | - | - |
| ホーム | / | プロダクト紹介、ログイン/サインアップ導線 | - |
| サインアップ | /signup | メール、パスワード、ユーザー名 | user.v1.UserService/RegisterUser |
| ログイン | /login | メール、パスワード | - |
| Todo一覧 | /todos | タイトル、完了、作成日 | todo.v1.TodoService/GetTodoList |
| Todo作成 | /todos/new | タイトル、説明、完了 | todo.v1.TodoService/CreateTodo |
