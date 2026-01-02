import { redirect } from 'next/navigation'
import { ConfirmSignupForm } from '@/features/auth/components/ConfirmSignupForm'

type SearchParams = Promise<{ [key: string]: string | string[] | undefined }>

type ConfirmSignupPageProps = {
  searchParams: SearchParams
}

export default async function ConfirmSignupPage({ searchParams }: ConfirmSignupPageProps) {
  const params = await searchParams
  const email = params.email

  if (!email || typeof email !== 'string') {
    redirect('/signup')
  }

  return (
    <main className="min-h-screen flex items-center justify-center p-4">
      <ConfirmSignupForm email={email} />
    </main>
  )
}
