"use client";

import { useEffect, useState } from "react";

import { getTodos } from "../api/todoApi";
import type { Todo } from "../types/todo";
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

  if (loading) {
    return <p>TODOを読み込み中...</p>;
  }

  if (error) {
    return <p role="alert">{error}</p>;
  }

  if (todos.length === 0) {
    return <p>TODOはまだ登録されていません。</p>;
  }

  return (
    <ul className="todo-list">
      {todos.map((todo) => (
        <TodoItem key={todo.id} todo={todo} />
      ))}
    </ul>
  );
}