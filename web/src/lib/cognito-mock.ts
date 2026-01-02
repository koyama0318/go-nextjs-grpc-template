type MockUser = {
  email: string
  password: string
  name: string
  confirmed: boolean
  confirmationCode: string
  sub: string
}

type MockSession = {
  sessionId: string
  cognitoSub: string
  email: string
  name: string
  accessToken: string
  accessTokenExp: number
  refreshToken: string
  createdAt: number
  lastAccessAt: number
  absoluteExpAt: number
  ttl: number
}

class MockCognitoStore {
  private users: Map<string, MockUser> = new Map()
  private sessions: Map<string, MockSession> = new Map()

  addUser(email: string, password: string, name: string): string {
    if (this.users.has(email)) {
      throw new Error('UsernameExistsException')
    }

    const confirmationCode = '123456'
    const sub = `mock-${Date.now()}-${Math.random().toString(36).substring(7)}`

    this.users.set(email, {
      email,
      password,
      name,
      confirmed: false,
      confirmationCode,
      sub
    })

    console.log(`[MOCK] User created: ${email}`)
    console.log(`[MOCK] Confirmation code: ${confirmationCode}`)

    return confirmationCode
  }

  confirmUser(email: string, code: string): void {
    const user = this.users.get(email)

    if (!user) {
      throw new Error('UserNotFoundException')
    }

    if (user.confirmationCode !== code) {
      throw new Error('CodeMismatchException')
    }

    user.confirmed = true
    console.log(`[MOCK] User confirmed: ${email}`)
  }

  getUser(email: string): MockUser | undefined {
    return this.users.get(email)
  }

  isConfirmed(email: string): boolean {
    const user = this.users.get(email)
    return user?.confirmed ?? false
  }

  checkPassword(email: string, password: string): boolean {
    const user = this.users.get(email)
    return user?.password === password
  }

  createSession(sessionId: string, session: MockSession): void {
    this.sessions.set(sessionId, session)
  }

  getSession(sessionId: string): MockSession | undefined {
    const session = this.sessions.get(sessionId)
    if (!session) return undefined

    const now = Math.floor(Date.now() / 1000)

    // 絶対タイムアウトチェック
    if (now > session.absoluteExpAt) {
      this.sessions.delete(sessionId)
      return undefined
    }

    // アイドルタイムアウトチェック（30分 = 1800秒）
    const IDLE_TIMEOUT = 1800
    if (now - session.lastAccessAt > IDLE_TIMEOUT) {
      this.sessions.delete(sessionId)
      return undefined
    }

    return session
  }

  updateSessionAccess(sessionId: string): void {
    const session = this.sessions.get(sessionId)
    if (session) {
      const now = Math.floor(Date.now() / 1000)
      session.lastAccessAt = now
      // TTLを延長（ただしabsoluteExpAtは変更しない）
      const newTtl = now + 1800 // 30分後
      session.ttl = Math.min(newTtl, session.absoluteExpAt)
    }
  }

  updateSessionTokens(sessionId: string, accessToken: string, accessTokenExp: number): void {
    const session = this.sessions.get(sessionId)
    if (session) {
      session.accessToken = accessToken
      session.accessTokenExp = accessTokenExp
    }
  }

  deleteSession(sessionId: string): void {
    this.sessions.delete(sessionId)
  }

  // TTL期限切れセッションの自動削除（定期的に呼び出す）
  cleanExpiredSessions(): void {
    const now = Math.floor(Date.now() / 1000)
    for (const [sessionId, session] of this.sessions.entries()) {
      if (now > session.ttl) {
        this.sessions.delete(sessionId)
      }
    }
  }
}

export const mockCognitoStore = new MockCognitoStore()

export async function mockSignUp(email: string, password: string, name: string) {
  // パスワードポリシーチェック
  if (password.length < 8) {
    throw new Error('InvalidPasswordException')
  }

  if (!/[A-Z]/.test(password) || !/[a-z]/.test(password) || !/[0-9]/.test(password)) {
    throw new Error('InvalidPasswordException')
  }

  const confirmationCode = mockCognitoStore.addUser(email, password, name)

  return {
    UserSub: `mock-${Date.now()}-${Math.random().toString(36).substring(7)}`,
    confirmationCode
  }
}

export async function mockConfirmSignUp(email: string, code: string) {
  mockCognitoStore.confirmUser(email, code)

  return {
    message: 'User confirmed successfully'
  }
}

export async function mockInitiateAuth(email: string, password: string) {
  const user = mockCognitoStore.getUser(email)

  if (!user) {
    throw new Error('UserNotFoundException')
  }

  if (!user.confirmed) {
    throw new Error('UserNotConfirmedException')
  }

  if (!mockCognitoStore.checkPassword(email, password)) {
    throw new Error('NotAuthorizedException')
  }

  // モックトークンを生成
  const accessToken = `mock-access-token-${Date.now()}`
  const refreshToken = `mock-refresh-token-${Date.now()}`

  // モックIDトークンを生成（Base64エンコードされたJWT風）
  const idTokenPayload = {
    sub: user.sub,
    email: user.email,
    name: user.name,
    exp: Math.floor(Date.now() / 1000) + 3600,
    iat: Math.floor(Date.now() / 1000)
  }

  const idToken = `header.${Buffer.from(JSON.stringify(idTokenPayload)).toString('base64')}.signature`

  console.log(`[MOCK] User authenticated: ${email}`)

  return {
    AuthenticationResult: {
      AccessToken: accessToken,
      IdToken: idToken,
      RefreshToken: refreshToken,
      ExpiresIn: 3600
    }
  }
}

export { mockCognitoStore as store }
