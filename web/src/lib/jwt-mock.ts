import { SignJWT } from 'jose'

// Mock JWT secret (must match Go API secret)
const MOCK_JWT_SECRET = 'mock-secret-key-for-development'

export type JWTPayload = {
  sub: string // user ID (UUID)
  email: string
  name: string
  cognito_sub: string
}

export async function generateMockJWT(payload: JWTPayload): Promise<string> {
  const secret = new TextEncoder().encode(MOCK_JWT_SECRET)

  const jwt = await new SignJWT(payload)
    .setProtectedHeader({ alg: 'HS256' })
    .setIssuedAt()
    .setExpirationTime('1h')
    .sign(secret)

  return jwt
}
