import type { LoginFormData } from '@/features/auth/models'
import { Button } from '@/ui-components/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/ui-components/card'
import { Input } from '@/ui-components/input'
import { Label } from '@/ui-components/label'

type LoginPresentationalProps = {
  emailId: string
  passwordId: string
  formData: LoginFormData
  error: string
  loading: boolean
  onFormDataChange: (formData: LoginFormData) => void
  onSubmit: (e: React.FormEvent) => void
}

export function LoginPresentational({
  emailId,
  passwordId,
  formData,
  error,
  loading,
  onFormDataChange,
  onSubmit
}: LoginPresentationalProps) {
  return (
    <Card className="w-full max-w-md">
      <CardHeader>
        <CardTitle>ログイン</CardTitle>
      </CardHeader>
      <CardContent>
        <form onSubmit={onSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor={emailId}>メール</Label>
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
            />
          </div>
          {error && <p className="text-sm text-destructive">{error}</p>}
          <Button type="submit" disabled={loading} className="w-full">
            {loading ? 'ログイン中...' : 'ログイン'}
          </Button>
        </form>
      </CardContent>
    </Card>
  )
}
