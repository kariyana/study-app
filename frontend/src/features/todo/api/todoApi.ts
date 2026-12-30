import type { 
    TodoListResponse,
    Todo,
    CreateTodoRequest,
    // UpdateTodoRequest
} from '../types/todo';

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