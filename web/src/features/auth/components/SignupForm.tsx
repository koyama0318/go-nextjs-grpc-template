'use client'

import { useRouter } from 'next/navigation'
import { useId, useState, useTransition } from 'react'
import { Button } from '@/ui-components/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/ui-components/card'
import { Input } from '@/ui-components/input'
import { Label } from '@/ui-components/label'
import { signupAction } from '../actions'
import type { SignupFormData } from '../models'

export function SignupForm() {
  const router = useRouter()
  const emailId = useId()
  const passwordId = useId()
  const nameId = useId()
  const [formData, setFormData] = useState<SignupFormData>({
    email: '',
    password: '',
    name: ''
  })
  const [error, setError] = useState('')
  const [isPending, startTransition] = useTransition()

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')

    startTransition(async () => {
      try {
        await signupAction(formData)
        router.push(`/signup/confirm?email=${encodeURIComponent(formData.email)}`)
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Network error occurred')
      }
    })
  }

  return (
    <Card className="w-full max-w-md">
      <CardHeader>
        <CardTitle>サインアップ</CardTitle>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor={emailId}>メールアドレス</Label>
            <Input
              id={emailId}
              type="email"
              value={formData.email}
              onChange={e => setFormData({ ...formData, email: e.target.value })}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor={passwordId}>パスワード</Label>
            <Input
              id={passwordId}
              type="password"
              value={formData.password}
              onChange={e => setFormData({ ...formData, password: e.target.value })}
              required
              minLength={8}
            />
            <p className="text-xs text-muted-foreground">
              8文字以上、大文字・小文字・数字・記号を含む
            </p>
          </div>
          <div className="space-y-2">
            <Label htmlFor={nameId}>名前</Label>
            <Input
              id={nameId}
              type="text"
              value={formData.name}
              onChange={e => setFormData({ ...formData, name: e.target.value })}
              required
              minLength={1}
              maxLength={100}
            />
          </div>
          {error && <p className="text-sm text-destructive">{error}</p>}
          <Button type="submit" disabled={isPending} className="w-full">
            {isPending ? '登録中...' : '登録'}
          </Button>
        </form>
      </CardContent>
    </Card>
  )
}
