"use client";

import { useState } from "react";

import type { Todo } from "../types/todo";

interface TodoItemProps {
  todo: Todo;
  onUpdated: (todo: Todo) => Promise<void>;
  onDeleted: (id: number) => Promise<void>;
  onCompleted: (todo: Todo) => Promise<void>;
}

export default function TodoItem({
  todo,
  onUpdated,
  onDeleted,
  onCompleted,
}: TodoItemProps) {
  const [editing, setEditing] = useState(false);
  const [title, setTitle] = useState(todo.title);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleUpdate() {
    const trimmedTitle = title.trim();

    if (!trimmedTitle) {
      setError("タイトルを入力してください");
      return;
    }

    setLoading(true);
    setError(null);

    try {
      await onUpdated({
        ...todo,
        title: trimmedTitle,
      });

      setEditing(false);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "更新に失敗しました"
      );
    } finally {
      setLoading(false);
    }
  }

  async function handleComplete() {
    setLoading(true);
    setError(null);

    try {
      await onCompleted(todo);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "完了処理に失敗しました"
      );
    } finally {
      setLoading(false);
    }
  }

  async function handleDelete() {
    if (!window.confirm("このTODOを削除しますか？")) {
      return;
    }

    setLoading(true);
    setError(null);

    try {
      await onDeleted(todo.id);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "削除に失敗しました"
      );
    } finally {
      setLoading(false);
    }
  }

  return (
    <li className="todo-item">
      {editing ? (
        <div className="todo-edit">
          <input
            type="text"
            value={title}
            onChange={(event) => setTitle(event.target.value)}
            disabled={loading}
          />

          <button onClick={handleUpdate} disabled={loading}>
            保存
          </button>

          <button
            onClick={() => {
              setTitle(todo.title);
              setEditing(false);
              setError(null);
            }}
            disabled={loading}
          >
            キャンセル
          </button>
        </div>
      ) : (
        <div className="todo-content">
          <span className="todo-title">{todo.title}</span>

          <span
            className={
              todo.completed
                ? "todo-status completed"
                : "todo-status pending"
            }
          >
            {todo.completed ? "完了" : "未完了"}
          </span>

          <div className="todo-actions">
            {!todo.completed && (
              <button onClick={handleComplete} disabled={loading}>
                完了
              </button>
            )}

            <button
              onClick={() => setEditing(true)}
              disabled={loading}
            >
              編集
            </button>

            <button onClick={handleDelete} disabled={loading}>
              削除
            </button>
          </div>
        </div>
      )}

      {error && <p role="alert">{error}</p>}
    </li>
  );
}