import TodoCreateFormContainer from './_containers/todo-create-form'

export default function NewTodoPage() {
  return (
    <main className="min-h-screen p-8">
      <div className="max-w-2xl mx-auto">
        <TodoCreateFormContainer />
      </div>
    </main>
  )
}
