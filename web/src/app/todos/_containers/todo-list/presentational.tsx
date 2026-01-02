import { Button } from '@/ui-components/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/ui-components/card'
import type { Todo } from '@/features/todos/models'

type TodoListPresentationalProps = {
  todos: Todo[] | undefined
  isLoading: boolean
  error: Error | null
  onCreateClick: () => void
}

export function TodoListPresentational({
  todos,
  isLoading,
  error,
  onCreateClick
}: TodoListPresentationalProps) {
  if (isLoading) {
    return (
      <main className="min-h-screen p-8">
        <div>読み込み中...</div>
      </main>
    )
  }

  return (
    <main className="min-h-screen p-8">
      <div className="max-w-4xl mx-auto">
        <div className="flex justify-between items-center mb-6">
          <h1 className="text-2xl font-bold">Todo一覧</h1>
          <Button onClick={onCreateClick}>新規作成</Button>
        </div>

        {error && (
          <p className="text-sm text-destructive mb-4">
            {error instanceof Error ? error.message : 'Network error occurred'}
          </p>
        )}

        {!todos || todos.length === 0 ? (
          <p className="text-muted-foreground">Todoがありません</p>
        ) : (
          <div className="space-y-4">
            {todos.map(todo => (
              <Card key={todo.id}>
                <CardHeader>
                  <div className="flex items-start justify-between">
                    <CardTitle className="text-lg">{todo.title}</CardTitle>
                    <div className="ml-4">
                      {todo.completed ? (
                        <span className="text-sm font-medium text-green-600">完了</span>
                      ) : (
                        <span className="text-sm text-muted-foreground">未完了</span>
                      )}
                    </div>
                  </div>
                </CardHeader>
                {(todo.description || todo.createdAt) && (
                  <CardContent>
                    {todo.description && (
                      <p className="text-muted-foreground">{todo.description}</p>
                    )}
                    {todo.createdAt && (
                      <p className="text-sm text-muted-foreground mt-2">
                        作成日: {new Date(todo.createdAt).toLocaleString('ja-JP')}
                      </p>
                    )}
                  </CardContent>
                )}
              </Card>
            ))}
          </div>
        )}
      </div>
    </main>
  )
}
