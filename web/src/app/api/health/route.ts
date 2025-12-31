import { createClient } from '@connectrpc/connect'
import { createGrpcTransport } from '@connectrpc/connect-node'
import { Health } from '@/lib/protogen/health/v1/health_connect'

export const runtime = 'nodejs'

type HealthResponse = { status: string | number }

export async function GET() {
  const addr = process.env.GRPC_ADDR || 'api:50051'
  const baseUrl = addr.startsWith('http') ? addr : `http://${addr}`

  const transport = createGrpcTransport({ baseUrl, httpVersion: '2' })
  const client = createClient(Health, transport)

  const resp = await client.check({ service: '' })

  return new Response(JSON.stringify({ status: resp.status } satisfies HealthResponse), {
    headers: { 'content-type': 'application/json' },
    status: 200
  })
}
