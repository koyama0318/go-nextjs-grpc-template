'use client'

import { useRouter } from 'next/navigation'
import { signIn } from 'next-auth/react'
import { useId, useState } from 'react'
import type { LoginFormData } from '@/features/auth/models'
import { LoginPresentational } from './presentational'

export function LoginContainer() {
  const router = useRouter()
  const emailId = useId()
  const passwordId = useId()
  const [formData, setFormData] = useState<LoginFormData>({
    email: '',
    password: ''
  })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)

    try {
      const result = await signIn('credentials', {
        email: formData.email,
        password: formData.password,
        redirect: false
      })

      if (result?.error) {
        setError('メールまたはパスワードが正しくありません')
        return
      }

      router.push('/todos')
    } catch (_err) {
      setError('Network error occurred')
    } finally {
      setLoading(false)
    }
  }

  return (
    <LoginPresentational
      emailId={emailId}
      passwordId={passwordId}
      formData={formData}
      error={error}
      loading={loading}
      onFormDataChange={setFormData}
      onSubmit={handleSubmit}
    />
  )
}
