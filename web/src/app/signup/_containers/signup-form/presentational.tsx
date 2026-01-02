import { Button } from '@/ui-components/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/ui-components/card'
import { Input } from '@/ui-components/input'
import { Label } from '@/ui-components/label'
import type { SignupFormData } from '@/features/auth/models'

type SignupPresentationalProps = {
  emailId: string
  passwordId: string
  nameId: string
  formData: SignupFormData
  error: string
  isPending: boolean
  onFormDataChange: (formData: SignupFormData) => void
  onSubmit: (e: React.FormEvent) => void
}

export function SignupPresentational({
  emailId,
  passwordId,
  nameId,
  formData,
  error,
  isPending,
  onFormDataChange,
  onSubmit
}: SignupPresentationalProps) {
  return (
    <Card className="w-full max-w-md">
      <CardHeader>
        <CardTitle>サインアップ</CardTitle>
      </CardHeader>
      <CardContent>
        <form onSubmit={onSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor={emailId}>メールアドレス</Label>
            <Input
              id={emailId}
              type="email"
              value={formData.email}
              onChange={e => onFormDataChange({ ...formData, email: e.target.value })}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor={passwordId}>パスワード</Label>
            <Input
              id={passwordId}
              type="password"
              value={formData.password}
              onChange={e => onFormDataChange({ ...formData, password: e.target.value })}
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
              onChange={e => onFormDataChange({ ...formData, name: e.target.value })}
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
