import NextAuth, { type DefaultSession, type User } from 'next-auth'
import Credentials from 'next-auth/providers/credentials'
import { mockCognitoStore } from './cognito-mock'

// Extend NextAuth types
declare module 'next-auth' {
  interface Session {
    user: {
      id: string
      cognitoSub: string
    } & DefaultSession['user']
  }

  interface User {
    cognitoSub: string
  }
}

const USE_MOCK = process.env.USE_COGNITO_MOCK === 'true'

export const { handlers, signIn, signOut, auth } = NextAuth({
  secret: process.env.NEXTAUTH_SECRET,
  providers: [
    Credentials({
      id: 'credentials',
      name: 'Credentials',
      credentials: {
        email: { label: 'Email', type: 'email' },
        password: { label: 'Password', type: 'password' }
      },
      async authorize(credentials) {
        if (!credentials?.email || !credentials?.password) {
          return null
        }

        const email = credentials.email as string
        const password = credentials.password as string

        if (!USE_MOCK) {
          // TODO: 本番環境ではCognito OAuth使用
          throw new Error('Production Cognito not implemented')
        }

        // Mock認証
        const user = mockCognitoStore.getUser(email)

        if (!user) {
          throw new Error('User not found')
        }

        if (!user.confirmed) {
          throw new Error('Email not confirmed')
        }

        if (!mockCognitoStore.checkPassword(email, password)) {
          throw new Error('Invalid password')
        }

        // NextAuthのUser型に変換
        return {
          id: user.sub, // Cognito sub
          email: user.email,
          name: user.name,
          cognitoSub: user.sub
        }
      }
    })
  ],
  session: {
    strategy: 'jwt',
    maxAge: 24 * 60 * 60 // 24時間
  },
  callbacks: {
    async jwt({ token, user }) {
      // 初回ログイン時
      if (user) {
        token.id = user.id
        token.cognitoSub = user.cognitoSub
      }
      return token
    },
    async session({ session, token }) {
      // セッションにユーザー情報を追加
      if (token && session.user) {
        session.user.id = token.id as string
        session.user.cognitoSub = token.cognitoSub as string
      }
      return session
    }
  },
  pages: {
    signIn: '/login'
  }
})
