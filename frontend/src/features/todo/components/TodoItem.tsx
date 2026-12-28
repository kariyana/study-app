import type { Todo } from '../types/todo';

interface TodoItemProps {
  todo: Todo;
}

export default function TodoItem({ todo }: TodoItemProps) {
  return (
    <li className="todo-item">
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
    </li>
  );
}