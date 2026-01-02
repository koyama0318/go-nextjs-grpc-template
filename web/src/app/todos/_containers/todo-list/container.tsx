'use client'

import { useRouter } from 'next/navigation'
import { useTodos } from '@/features/todos/hooks/use-todos'
import { TodoListPresentational } from './presentational'

export function TodoListContainer() {
  const router = useRouter()
  const { data: todos, isLoading, error } = useTodos()

  const handleCreateClick = () => {
    router.push('/todos/new')
  }

  return (
    <TodoListPresentational
      todos={todos}
      isLoading={isLoading}
      error={error}
      onCreateClick={handleCreateClick}
    />
  )
}
