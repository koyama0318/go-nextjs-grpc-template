'use server'

import type { TodoFormData } from './models'
import { headers } from 'next/headers'

export async function createTodoAction(formData: TodoFormData) {
  try {
    const hdrs = await headers()
    const cookie = hdrs.get('cookie') ?? ''
    const res = await fetch(
      `${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:3000'}/api/todos`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', cookie },
        body: JSON.stringify(formData)
      }
    )

    if (!res.ok) {
      const data = await res.json()
      throw new Error(data.error || 'Todo creation failed')
    }

    return { success: true }
  } catch (error) {
    throw new Error(error instanceof Error ? error.message : 'Network error occurred')
  }
}
