import { NextRequest, NextResponse } from 'next/server'
import { mockConfirmSignUp } from '@/lib/cognito-mock'

export async function POST(request: NextRequest) {
  try {
    const body = await request.json()
    const { email, code } = body

    if (!email || !code) {
      return NextResponse.json(
        { error: 'Email and confirmation code are required' },
        { status: 400 }
      )
    }

    await mockConfirmSignUp(email, code)

    return NextResponse.json({
      message: 'Email confirmed successfully. You can now log in.'
    })
  } catch (error) {
    console.error('Confirmation error:', error)

    if (error instanceof Error) {
      if (error.message === 'UserNotFoundException') {
        return NextResponse.json({ error: 'User not found' }, { status: 404 })
      }
      if (error.message === 'CodeMismatchException') {
        return NextResponse.json({ error: 'Invalid confirmation code' }, { status: 400 })
      }
    }

    return NextResponse.json({ error: 'Confirmation failed' }, { status: 500 })
  }
}
