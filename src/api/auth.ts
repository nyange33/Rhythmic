import { request, requestWithAuth } from './client';

export interface RegisterRequest {
  username: string;
  email: string;
  password: string;
  role?: string;
}

export interface LoginRequest {
  identifier: string;
  password: string;
}

export interface AuthResponse {
  token: string;
  user: {
    id: string;
    username: string;
    bio?: string;
    email: string;
    role: string;
    avatar_url?: string;
    created_at: string;
  };
}

export async function register(data: RegisterRequest): Promise<AuthResponse> {
  return request<AuthResponse>('/auth/register', {
    method: 'POST',
    body: JSON.stringify(data),
  });
}

export async function login(data: LoginRequest): Promise<AuthResponse> {
  return request<AuthResponse>('/auth/login', {
    method: 'POST',
    body: JSON.stringify(data),
  });
}

export async function getCurrentUser(token: string): Promise<AuthResponse["user"]> {
  return requestWithAuth<AuthResponse["user"]>("/auth/me", {}, token);
}

export async function updateAvatar(avatarUrl: string, token: string): Promise<AuthResponse["user"]> {
  return requestWithAuth<AuthResponse["user"]>("/users/me/avatar", {
    method: "PUT",
    body: JSON.stringify({ avatar_url: avatarUrl }),
  }, token);
}

export async function lookupUser(username: string): Promise<AuthResponse["user"]> {
  return request<AuthResponse["user"]>(`/users/lookup?username=${encodeURIComponent(username)}`);
}

export async function updateProfile(data: { username: string; bio: string }, token: string): Promise<AuthResponse["user"]> {
  return requestWithAuth<AuthResponse["user"]>("/users/me", {
    method: "PUT",
    body: JSON.stringify(data),
  }, token);
}
