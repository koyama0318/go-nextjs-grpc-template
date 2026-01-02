import { auth } from '@/lib/auth'

export const runtime = 'nodejs'

export async function GET() {
  try {
    // NextAuthセッション取得
    const session = await auth()

    if (!session?.user) {
      return new Response(JSON.stringify({ error: 'Unauthorized' }), {
        status: 401,
        headers: { 'content-type': 'application/json' }
      })
    }

    return new Response(
      JSON.stringify({
        user: {
          id: session.user.id,
          email: session.user.email,
          name: session.user.name,
          cognitoSub: session.user.cognitoSub
        }
      }),
      {
        status: 200,
        headers: { 'content-type': 'application/json' }
      }
    )
  } catch (error: unknown) {
    console.error('Get user error:', error)

    return new Response(JSON.stringify({ error: 'Internal server error' }), {
      status: 500,
      headers: { 'content-type': 'application/json' }
    })
  }
}
