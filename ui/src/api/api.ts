import { createClient } from "@connectrpc/connect";
import { TodoService } from "../gen/v1/todo_pb"
import { createConnectTransport } from "@connectrpc/connect-web";

const transport = createConnectTransport({
    baseUrl: import.meta.env.VITE_API_BASE_URL,
});
const client = createClient(TodoService, transport);

export async function listTodos(params: { limit: number, offset: number }) {
    return await client.listTodos(params);
}


export async function uposertTodo(params: { id?: string, title: string, content: string, createdAt: string, updatedAt: string }) {
    return await client.upsertTodo(params);
}


export async function deleteTodo(params: { id: string }) {
    return await client.deleteTodo(params);
}

