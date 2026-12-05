import { request, requestWithAuth } from "./client";
export interface Playlist { id: string; name: string; description: string; user_id: string; track_ids: string[]; cover_url: string; is_public: boolean; created_at: string; updated_at: string; }
export interface CreatePlaylistRequest { name: string; description?: string; cover_url?: string; is_public?: boolean; track_ids?: string[]; }
export interface UpdatePlaylistRequest { name?: string; description?: string; cover_url?: string; is_public?: boolean; }
export async function getUserPlaylists(token?: string): Promise<Playlist[]> {
  return requestWithAuth<Playlist[]>("/playlists", {}, token);
}
export async function getPlaylist(id: string, token?: string): Promise<Playlist> {
  return requestWithAuth<Playlist>(`/playlists/${encodeURIComponent(id)}`, {}, token);
}
export async function createPlaylist(data: CreatePlaylistRequest, token?: string): Promise<Playlist> {
  return requestWithAuth<Playlist>("/playlists", { method: "POST", body: JSON.stringify(data) }, token);
}
export async function updatePlaylist(id: string, data: UpdatePlaylistRequest, token?: string): Promise<Playlist> {
  return requestWithAuth<Playlist>(`/playlists/${encodeURIComponent(id)}`, { method: "PUT", body: JSON.stringify(data) }, token);
}
export async function deletePlaylist(id: string, token?: string): Promise<void> {
  return requestWithAuth<void>(`/playlists/${encodeURIComponent(id)}`, { method: "DELETE" }, token);
}
export async function addTrackToPlaylist(playlistId: string, trackId: string, token?: string): Promise<void> {
  return requestWithAuth<void>(`/playlists/${encodeURIComponent(playlistId)}/tracks`, { method: "POST", body: JSON.stringify({ track_id: trackId }) }, token);
}
export async function removeTrackFromPlaylist(playlistId: string, trackId: string, token?: string): Promise<void> {
  return requestWithAuth<void>(`/playlists/${encodeURIComponent(playlistId)}/tracks/${encodeURIComponent(trackId)}`, { method: "DELETE" }, token);
}
