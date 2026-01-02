'use client'

import { useRouter } from 'next/navigation'
import { useId, useState, useTransition } from 'react'
import { createTodoAction } from '@/features/todos/actions'
import type { TodoFormData } from '@/features/todos/models'
import { TodoCreateFormPresentational } from './presentational'

export function TodoCreateFormContainer() {
  const router = useRouter()
  const titleId = useId()
  const descriptionId = useId()
  const [formData, setFormData] = useState<TodoFormData>({
    title: '',
    description: ''
  })
  const [error, setError] = useState('')
  const [isPending, startTransition] = useTransition()

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')

    startTransition(async () => {
      try {
        await createTodoAction(formData)
        router.push('/todos')
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Network error occurred')
      }
    })
  }

  const handleCancel = () => {
    router.back()
  }

  return (
    <TodoCreateFormPresentational
      titleId={titleId}
      descriptionId={descriptionId}
      formData={formData}
      error={error}
      isPending={isPending}
      onFormDataChange={setFormData}
      onSubmit={handleSubmit}
      onCancel={handleCancel}
    />
  )
}
