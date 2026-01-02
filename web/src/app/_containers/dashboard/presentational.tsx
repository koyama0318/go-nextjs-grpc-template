type DashboardPresentationalProps = {
  healthStatus: string
}

export function DashboardPresentational({ healthStatus }: DashboardPresentationalProps) {
  return (
    <main style={{ padding: 16 }}>
      <h1>Home</h1>
      <p>API health: {healthStatus}</p>
    </main>
  )
}
