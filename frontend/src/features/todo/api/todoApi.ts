import type { TodoListResponse } from '../types/todo';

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