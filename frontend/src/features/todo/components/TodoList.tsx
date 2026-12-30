"use client";

import { useEffect, useState } from "react";

import { getTodos } from "../api/todoApi";
import type { Todo } from "../types/todo";

import TodoForm from "./TodoForm";
import TodoItem from "./TodoItem";

export default function TodoList() {
  const [todos, setTodos] = useState<Todo[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;

    async function loadTodos() {
      try {
        const response = await getTodos();

        if (active) {
          setTodos(response.todos);
        }
      } catch (err) {
        if (active) {
          setError(
            err instanceof Error
              ? err.message
              : "TODOの取得に失敗しました。"
          );
        }
      } finally {
        if (active) {
          setLoading(false);
        }
      }
    }

    loadTodos();

    return () => {
      active = false;
    };
  }, []);

  function handleCreated(todo: Todo) {
    setTodos((currentTodos) => [
      ...currentTodos,
      todo,
    ]);
  }

  return (
    <section>
      <TodoForm onCreated={handleCreated} />

      <h2>TODO一覧</h2>

      {loading && <p>TODOを読み込み中...</p>}

      {error && (
        <p role="alert">{error}</p>
      )}

      {!loading && !error && todos.length === 0 && (
        <p>TODOはまだ登録されていません。</p>
      )}

      {!loading && !error && todos.length > 0 && (
        <ul className="todo-list">
          {todos.map((todo) => (
            <TodoItem key={todo.id} todo={todo} />
          ))}
        </ul>
      )}
    </section>
  );
}