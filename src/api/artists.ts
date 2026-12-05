import { request, requestWithAuth } from "./client";
export interface Artist {
  id: string;
  user_id: string;
  display_name: string;
  bio: string;
  cover_url: string;
  profile_image_url: string;
  followers_count: number;
  total_plays: number;
  total_likes: number;
  track_ids: string[];
  album_ids: string[];
  created_at: string;
  updated_at: string;
}
export interface CreateArtistRequest { user_id: string; display_name: string; bio?: string; cover_url?: string; profile_image_url?: string; }
export interface UpdateArtistRequest { display_name?: string; bio?: string; cover_url?: string; profile_image_url?: string; }
export async function getAllArtists(): Promise<Artist[]> { return request<Artist[]>("/artists"); }
export async function getArtist(id: string): Promise<Artist> { return request<Artist>(`/artists/${encodeURIComponent(id)}`); }
export async function getArtistByUserId(userId: string): Promise<Artist> { return request<Artist>(`/artists/user/${encodeURIComponent(userId)}`); }
export async function createArtist(data: CreateArtistRequest, token?: string): Promise<Artist> {
  return requestWithAuth<Artist>("/artists", { method: "POST", body: JSON.stringify(data) }, token);
}
export async function updateArtist(id: string, data: UpdateArtistRequest, token?: string): Promise<Artist> {
  return requestWithAuth<Artist>(`/artists/${encodeURIComponent(id)}`, { method: "PUT", body: JSON.stringify(data) }, token);
}
export async function deleteArtist(id: string, token?: string): Promise<void> {
  return requestWithAuth<void>(`/artists/${encodeURIComponent(id)}`, { method: "DELETE" }, token);
}
