import { SignJWT, jwtVerify } from 'jose'

/**
 * Service Token（内部JWT）の生成・検証
 *
 * 用途：
 * - Next.js BFF → Go gRPC間の認証
 * - Cognitoとは独立した内部トークン
 * - Audience, Issuerをアプリケーション用に設定
 */

// Service Token用のシークレット（本番ではKMSやSecrets Manager推奨）
const SERVICE_TOKEN_SECRET = new TextEncoder().encode(
  process.env.SERVICE_TOKEN_SECRET || 'service-token-secret-key-for-development'
)

const ISSUER = 'sorosoro-bff'
const AUDIENCE = 'sorosoro-api'

export type ServiceTokenPayload = {
  sub: string // アプリケーションのユーザーID（Cognito subではない）
  email: string
  name: string
  cognitoSub: string // 参照用（gRPCでは使用しない）
}

/**
 * Service Token生成
 * Next.js → gRPC呼び出し時に使用
 */
export async function generateServiceToken(payload: ServiceTokenPayload): Promise<string> {
  const token = await new SignJWT({
    sub: payload.sub,
    email: payload.email,
    name: payload.name,
    cognito_sub: payload.cognitoSub
  })
    .setProtectedHeader({ alg: 'HS256' })
    .setIssuer(ISSUER)
    .setAudience(AUDIENCE)
    .setIssuedAt()
    .setExpirationTime('1h') // Service Tokenは短命
    .sign(SERVICE_TOKEN_SECRET)

  return token
}

/**
 * Service Token検証
 * Go API側で検証（Node.jsでも検証可能）
 */
export async function verifyServiceToken(token: string): Promise<ServiceTokenPayload> {
  try {
    const { payload } = await jwtVerify(token, SERVICE_TOKEN_SECRET, {
      issuer: ISSUER,
      audience: AUDIENCE
    })

    return {
      sub: payload.sub as string,
      email: payload.email as string,
      name: payload.name as string,
      cognitoSub: payload.cognito_sub as string
    }
  } catch (error) {
    throw new Error(`Invalid service token: ${error}`)
  }
}
