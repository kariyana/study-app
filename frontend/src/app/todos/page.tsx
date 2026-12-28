import TodoList from "@/features/todo/components/TodoList";

export default function TodosPage() {
  return (
    <main className="container">
      <h1>TODO管理</h1>
      <p>登録されているTODOの一覧です。</p>

      <TodoList />
    </main>
  );
}