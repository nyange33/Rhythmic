import { requestWithAuth } from "./client";
export interface User { id: string; username: string; email: string; role: string; created_at: string; }
export interface CreateUserRequest { username: string; email: string; password: string; role?: string; }
export async function getUser(id: string, token?: string): Promise<User> {
  return requestWithAuth<User>(`/users/${encodeURIComponent(id)}`, {}, token);
}
export async function createUser(data: CreateUserRequest, token?: string): Promise<User> {
  return requestWithAuth<User>("/users", { method: "POST", body: JSON.stringify(data) }, token);
}
export async function deleteUser(id: string, token?: string): Promise<void> {
  return requestWithAuth<void>(`/users/${encodeURIComponent(id)}`, { method: "DELETE" }, token);
}
