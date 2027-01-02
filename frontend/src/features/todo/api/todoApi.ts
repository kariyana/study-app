import type { 
    TodoListResponse,
    Todo,
    CreateTodoRequest,
    // UpdateTodoRequest
} from '../types/todo';

// TODO一覧取得
export async function getTodos(): Promise<TodoListResponse> {
    const response = await fetch("/api/v1/todos", {
        method: "GET",
        cache: "no-cache",
    });
    
    if (!response.ok) {
        throw new Error(
            `Failed to fetch todos: ${response.status} ${response.statusText}`
        );
    }

    return (await response.json()) as TodoListResponse;
}

// TODO作成
export async function createTodo(request: CreateTodoRequest): Promise<Todo> {
    const response = await fetch("/api/v1/todos", {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
        },
        body: JSON.stringify(request),
    });

    if (!response.ok) {
        throw new Error(
            `Failed to create todo: ${response.status} ${response.statusText}`
        );
    }

    return (await response.json()) as Todo;
}

// TODO更新
export async function updateTodo(id: number, title: string): Promise<Todo> {
    const response = await fetch(`/api/v1/todos/${id}`, {
        method: "PUT",
        headers: {
            "Content-Type": "application/json",
        },
        body: JSON.stringify({ title }),
    });

    if (!response.ok) {
        throw new Error(
            `Failed to update todo: ${response.status} ${response.statusText}`
        );
    }

    return (await response.json()) as Todo;
}

// TODO完了
export async function completeTodo(id: number): Promise<Todo> {
    const response = await fetch(`/api/v1/todos/${id}/complete`, {
        method: "PATCH",
    });

    if (!response.ok) {
        throw new Error(
            `Failed to complete todo: ${response.status} ${response.statusText}`
        );
    }

    return (await response.json()) as Todo;
}

// TODO削除
export async function deleteTodo(id: number): Promise<void> {
    const response = await fetch(`/api/v1/todos/${id}`, {
        method: "DELETE",
    });

    if (!response.ok) {
        throw new Error(
            `Failed to delete todo: ${response.status} ${response.statusText}`
        );
    }
}