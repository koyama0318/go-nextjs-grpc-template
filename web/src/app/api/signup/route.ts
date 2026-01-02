import { NextRequest, NextResponse } from 'next/server'
import { mockSignUp } from '@/lib/cognito-mock'

export async function POST(request: NextRequest) {
  try {
    const body = await request.json()
    const { email, password, name } = body

    if (!email || !password || !name) {
      return NextResponse.json({ error: 'Email, password, and name are required' }, { status: 400 })
    }

    const result = await mockSignUp(email, password, name)

    return NextResponse.json({
      message: 'Signup successful. Please check your email for confirmation code.',
      userSub: result.UserSub
    })
  } catch (error) {
    console.error('Signup error:', error)

    if (error instanceof Error) {
      if (error.message === 'UsernameExistsException') {
        return NextResponse.json({ error: 'User already exists' }, { status: 409 })
      }
      if (error.message === 'InvalidPasswordException') {
        return NextResponse.json(
          {
            error:
              'Password must be at least 8 characters and contain uppercase, lowercase, and numbers'
          },
          { status: 400 }
        )
      }
    }

    return NextResponse.json({ error: 'Signup failed' }, { status: 500 })
  }
}
