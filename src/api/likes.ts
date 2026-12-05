import { requestWithAuth } from "./client";
export interface Like { id: string; user_id: string; track_id: string; created_at: string; }
export async function getUserLikes(token?: string): Promise<Like[]> {
  return requestWithAuth<Like[]>("/likes", {}, token);
}
export async function createLike(trackId: string, token?: string): Promise<Like> {
  return requestWithAuth<Like>("/likes", { method: "POST", body: JSON.stringify({ track_id: trackId }) }, token);
}
export async function deleteLike(trackId: string, token?: string): Promise<void> {
  return requestWithAuth<void>(`/likes/track/${encodeURIComponent(trackId)}`, { method: "DELETE" }, token);
}
