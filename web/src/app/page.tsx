import DashboardContainer from './_containers/dashboard'

async function fetchHealth(): Promise<{ status: string }> {
  const base = process.env.NEXT_PUBLIC_SELF_ORIGIN || 'http://localhost:3000'
  const res = await fetch(`${base}/api/health`, { cache: 'no-store' })
  if (!res.ok) {
    return { status: `error: ${res.status}` }
  }
  return res.json()
}

export default async function Home() {
  const health = await fetchHealth()
  return <DashboardContainer healthStatus={health.status} />
}
