'use client'

import { useQuery } from '@tanstack/react-query'
import type { Todo } from '../models'

async function fetchTodos(): Promise<Todo[]> {
  const res = await fetch(`/api/todos`)

  if (!res.ok) {
    const data = await res.json()
    throw new Error(data.error || 'Failed to fetch todos')
  }

  const data = await res.json()
  return data.todos
}

export function useTodos() {
  return useQuery({
    queryKey: ['todos'],
    queryFn: () => fetchTodos()
  })
}
