'use client'

import { useRouter } from 'next/navigation'
import { useId, useState, useTransition } from 'react'
import { Button } from '@/ui-components/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/ui-components/card'
import { Input } from '@/ui-components/input'
import { Label } from '@/ui-components/label'
import { createTodoAction } from '../actions'
import type { TodoFormData } from '../models'

export function TodoForm() {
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

  return (
    <Card className="w-full max-w-2xl">
      <CardHeader>
        <CardTitle>Todo作成</CardTitle>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor={titleId}>タイトル</Label>
            <Input
              id={titleId}
              type="text"
              value={formData.title}
              onChange={e => setFormData({ ...formData, title: e.target.value })}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor={descriptionId}>説明</Label>
            <textarea
              id={descriptionId}
              value={formData.description}
              onChange={e => setFormData({ ...formData, description: e.target.value })}
              className="flex min-h-[80px] w-full rounded-md border border-input bg-background px-3 py-2 text-base ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50 md:text-sm"
              rows={5}
            />
          </div>
          {error && <p className="text-sm text-destructive">{error}</p>}
          <div className="flex gap-4">
            <Button
              type="button"
              variant="outline"
              onClick={() => router.back()}
              className="flex-1">
              キャンセル
            </Button>
            <Button type="submit" disabled={isPending} className="flex-1">
              {isPending ? '作成中...' : '作成'}
            </Button>
          </div>
        </form>
      </CardContent>
    </Card>
  )
}
