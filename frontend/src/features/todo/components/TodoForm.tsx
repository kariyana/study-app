"use client";

import { useState } from "react";

import { createTodo } from "../api/todoApi";
import type { Todo } from "../types/todo";

interface TodoFormProps {
  onCreated: (todo: Todo) => void;
}

export default function TodoForm({ onCreated }: TodoFormProps) {
  const [title, setTitle] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleSubmit(
    event: React.SubmitEvent<HTMLFormElement>
  ) {
    event.preventDefault();

    const trimmedTitle = title.trim();

    if (!trimmedTitle) {
      setError("タイトルを入力してください。");
      return;
    }

    setSubmitting(true);
    setError(null);

    try {
      const createdTodo = await createTodo({
        title: trimmedTitle,
      });

      setTitle("");
      onCreated(createdTodo);
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "TODOの作成に失敗しました。"
      );
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form onSubmit={handleSubmit} className="todo-form">
      <label htmlFor="todo-title">
        新しいTODO
      </label>

      <div className="todo-form-row">
        <input
          id="todo-title"
          type="text"
          value={title}
          onChange={(event) => {
            setTitle(event.target.value);
          }}
          placeholder="TODOのタイトルを入力"
          disabled={submitting}
          maxLength={255}
        />

        <button
          type="submit"
          disabled={submitting}
        >
          {submitting ? "保存中..." : "追加"}
        </button>
      </div>

      {error && (
        <p role="alert" className="form-error">
          {error}
        </p>
      )}
    </form>
  );
}