import { auth } from '@/lib/auth'
import { ensureUser } from '@/lib/ensure-user'
import { createGrpcClient } from '@/lib/grpc-client'
import { TodoService } from '@/lib/protogen/todo/v1/todo_connect'
import { generateServiceToken } from '@/lib/service-token'

export const runtime = 'nodejs'

type TodoItem = {
  id: string
  userId: string
  title: string
  description: string
  completed: boolean
  createdAt: string
  updatedAt: string
}

type GetTodosResponse = {
  todos: TodoItem[]
}

type CreateTodoRequest = {
  title: string
  description: string
}

type CreateTodoResponse = {
  todo: TodoItem
}

export async function GET() {
  try {
    // NextAuthセッション取得
    const session = await auth()
    if (!session?.user) {
      return new Response(JSON.stringify({ error: 'Unauthorized' }), {
        status: 401,
        headers: { 'content-type': 'application/json' }
      })
    }

    // DB上のユーザー（UUID）を確実に用意し、そのUUIDをService Tokenのsubに使う
    const ensuredUserId = await ensureUser(
      session.user.cognitoSub,
      session.user.email!,
      session.user.name || ''
    )
    if (!ensuredUserId) {
      return new Response(JSON.stringify({ error: 'User provisioning is disabled or failed' }), {
        status: 500,
        headers: { 'content-type': 'application/json' }
      })
    }

    // 内部JWT（Service Token）生成
    const serviceToken = await generateServiceToken({
      sub: ensuredUserId, // アプリケーションユーザーUUID
      email: session.user.email!,
      name: session.user.name!,
      cognitoSub: session.user.cognitoSub
    })

    // Service TokenをAuthorizationヘッダーに設定してgRPC呼び出し
    const client = createGrpcClient(TodoService, serviceToken)
    const resp = await client.getTodoList({})

    const todos: TodoItem[] = resp.todoList.map(todo => ({
      id: todo.id,
      userId: todo.userId,
      title: todo.title,
      description: todo.description,
      completed: todo.completed,
      createdAt: todo.createdAt?.toJsonString() || '',
      updatedAt: todo.updatedAt?.toJsonString() || ''
    }))

    return new Response(JSON.stringify({ todos } satisfies GetTodosResponse), {
      status: 200,
      headers: { 'content-type': 'application/json' }
    })
  } catch (error) {
    console.error('Get todos error:', error)
    return new Response(JSON.stringify({ error: 'Internal server error' }), {
      status: 500,
      headers: { 'content-type': 'application/json' }
    })
  }
}

export async function POST(req: Request) {
  try {
    const body = (await req.json()) as CreateTodoRequest

    if (!body.title) {
      return new Response(JSON.stringify({ error: 'title is required' }), {
        status: 400,
        headers: { 'content-type': 'application/json' }
      })
    }

    // NextAuthセッション取得
    const session = await auth()
    if (!session?.user) {
      return new Response(JSON.stringify({ error: 'Unauthorized' }), {
        status: 401,
        headers: { 'content-type': 'application/json' }
      })
    }

    // DB上のユーザー（UUID）を確実に用意し、そのUUIDをService Tokenのsubに使う
    const ensuredUserId = await ensureUser(
      session.user.cognitoSub,
      session.user.email!,
      session.user.name || ''
    )
    if (!ensuredUserId) {
      return new Response(JSON.stringify({ error: 'User provisioning is disabled or failed' }), {
        status: 500,
        headers: { 'content-type': 'application/json' }
      })
    }

    // 内部JWT（Service Token）生成
    const serviceToken = await generateServiceToken({
      sub: ensuredUserId,
      email: session.user.email!,
      name: session.user.name!,
      cognitoSub: session.user.cognitoSub
    })

    // Service TokenをAuthorizationヘッダーに設定してgRPC呼び出し
    const client = createGrpcClient(TodoService, serviceToken)
    const resp = await client.createTodo({
      title: body.title,
      description: body.description || ''
    })

    if (!resp.todo) {
      return new Response(JSON.stringify({ error: 'Todo creation failed' }), {
        status: 500,
        headers: { 'content-type': 'application/json' }
      })
    }

    const todo: TodoItem = {
      id: resp.todo.id,
      userId: resp.todo.userId,
      title: resp.todo.title,
      description: resp.todo.description,
      completed: resp.todo.completed,
      createdAt: resp.todo.createdAt?.toJsonString() || '',
      updatedAt: resp.todo.updatedAt?.toJsonString() || ''
    }

    return new Response(JSON.stringify({ todo } satisfies CreateTodoResponse), {
      status: 201,
      headers: { 'content-type': 'application/json' }
    })
  } catch (error) {
    console.error('Create todo error:', error)
    return new Response(JSON.stringify({ error: 'Internal server error' }), {
      status: 500,
      headers: { 'content-type': 'application/json' }
    })
  }
}
