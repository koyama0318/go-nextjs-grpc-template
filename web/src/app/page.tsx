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
  return (
    <main style={{ padding: 16 }}>
      <h1>Home</h1>
      <p>API health: {health.status}</p>
    </main>
  )
}
