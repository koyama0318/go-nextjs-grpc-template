import type { ServiceType } from '@bufbuild/protobuf'
import { createClient } from '@connectrpc/connect'
import { createGrpcTransport } from '@connectrpc/connect-node'

export function createGrpcClient<T extends ServiceType>(
  service: T,
  token?: string // JWT token
) {
  const addr = process.env.GRPC_ADDR || 'api:50051'
  const baseUrl = addr.startsWith('http') ? addr : `http://${addr}`

  const transport = createGrpcTransport({
    baseUrl,
    httpVersion: '2',
    // Add JWT to metadata if provided
    interceptors: token
      ? [
          next => async req => {
            req.header.set('authorization', `Bearer ${token}`)
            return await next(req)
          }
        ]
      : []
  })

  return createClient(service, transport)
}
