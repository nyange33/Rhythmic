import { requestWithAuth } from "./client";
export interface Follow { id: string; user_id: string; artist_id: string; created_at: string; }
export interface CreateFollowRequest { artist_id: string; }
export async function getUserFollows(token?: string): Promise<Follow[]> {
  return requestWithAuth<Follow[]>("/follows", {}, token);
}
export async function getArtistFollowers(artistId: string, token?: string): Promise<Follow[]> {
  return requestWithAuth<Follow[]>(`/follows/artist/${encodeURIComponent(artistId)}`, {}, token);
}
export async function checkFollow(artistId: string, token?: string): Promise<{ is_following: boolean }> {
  return requestWithAuth<{ is_following: boolean }>(`/follows/check?artist_id=${encodeURIComponent(artistId)}`, {}, token);
}
export async function createFollow(data: CreateFollowRequest, token?: string): Promise<Follow> {
  return requestWithAuth<Follow>("/follows", { method: "POST", body: JSON.stringify(data) }, token);
}
export async function deleteFollow(artistId: string, token?: string): Promise<void> {
  return requestWithAuth<void>(`/follows/artist/${encodeURIComponent(artistId)}`, { method: "DELETE" }, token);
}
export async function unfollow(artistId: string, token?: string): Promise<void> {
  return deleteFollow(artistId, token);
}
