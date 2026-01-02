'use server'

import type { ConfirmSignupFormData, SignupFormData } from './models'

export async function signupAction(formData: SignupFormData) {
  try {
    const res = await fetch(
      `${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:3000'}/api/signup`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(formData)
      }
    )

    if (!res.ok) {
      const data = await res.json()
      throw new Error(data.error || 'Signup failed')
    }

    return { success: true }
  } catch (error) {
    throw new Error(error instanceof Error ? error.message : 'Network error occurred')
  }
}

export async function confirmSignupAction(formData: ConfirmSignupFormData) {
  try {
    const res = await fetch(
      `${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:3000'}/api/signup/confirm`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(formData)
      }
    )

    if (!res.ok) {
      const data = await res.json()
      throw new Error(data.error || 'Confirmation failed')
    }

    return { success: true }
  } catch (error) {
    throw new Error(error instanceof Error ? error.message : 'Network error occurred')
  }
}
