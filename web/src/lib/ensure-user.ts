import { createGrpcClient } from '@/lib/grpc-client'
import { UserService } from '@/lib/protogen/user/v1/user_connect'
import { generateServiceToken } from '@/lib/service-token'

const ENABLE_BFF_PROVISION = process.env.ENABLE_BFF_PROVISION === 'true'

export async function ensureUser(
  cognitoSub: string,
  email: string,
  name: string
): Promise<string | undefined> {
  // No-op unless explicitly enabled
  if (!ENABLE_BFF_PROVISION) return
  if (!cognitoSub || !email) return

  // 認証必須のため、暫定のService Tokenを付与して呼び出す（subはCognitoのsubで問題ない）
  const provisionalToken = await generateServiceToken({
    sub: cognitoSub,
    email,
    name: name ?? '',
    cognitoSub
  })
  const client = createGrpcClient(UserService, provisionalToken)
  // Backend is idempotent: returns existing or creates a new one
  const resp = await client.registerUser({
    cognitoSub,
    email,
    name: name ?? ''
  })
  return resp.user?.id
}
