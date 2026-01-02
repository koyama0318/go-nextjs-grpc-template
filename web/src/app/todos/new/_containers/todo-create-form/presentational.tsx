import { Button } from '@/ui-components/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/ui-components/card'
import { Input } from '@/ui-components/input'
import { Label } from '@/ui-components/label'
import type { TodoFormData } from '@/features/todos/models'

type TodoCreateFormPresentationalProps = {
  titleId: string
  descriptionId: string
  formData: TodoFormData
  error: string
  isPending: boolean
  onFormDataChange: (formData: TodoFormData) => void
  onSubmit: (e: React.FormEvent) => void
  onCancel: () => void
}

export function TodoCreateFormPresentational({
  titleId,
  descriptionId,
  formData,
  error,
  isPending,
  onFormDataChange,
  onSubmit,
  onCancel
}: TodoCreateFormPresentationalProps) {
  return (
    <Card className="w-full max-w-2xl">
      <CardHeader>
        <CardTitle>Todo作成</CardTitle>
      </CardHeader>
      <CardContent>
        <form onSubmit={onSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor={titleId}>タイトル</Label>
            <Input
              id={titleId}
              type="text"
              value={formData.title}
              onChange={e => onFormDataChange({ ...formData, title: e.target.value })}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor={descriptionId}>説明</Label>
            <textarea
              id={descriptionId}
              value={formData.description}
              onChange={e => onFormDataChange({ ...formData, description: e.target.value })}
              className="flex min-h-[80px] w-full rounded-md border border-input bg-background px-3 py-2 text-base ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50 md:text-sm"
              rows={5}
            />
          </div>
          {error && <p className="text-sm text-destructive">{error}</p>}
          <div className="flex gap-4">
            <Button type="button" variant="outline" onClick={onCancel} className="flex-1">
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
