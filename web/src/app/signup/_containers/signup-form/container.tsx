'use client'

import { useRouter } from 'next/navigation'
import { useId, useState, useTransition } from 'react'
import { signupAction } from '@/features/auth/actions'
import type { SignupFormData } from '@/features/auth/models'
import { SignupPresentational } from './presentational'

export function SignupContainer() {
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
    <SignupPresentational
      emailId={emailId}
      passwordId={passwordId}
      nameId={nameId}
      formData={formData}
      error={error}
      isPending={isPending}
      onFormDataChange={setFormData}
      onSubmit={handleSubmit}
    />
  )
}
