import { request, requestWithAuth } from "./client";
export interface Album { id: string; title: string; artist_id: string; artist_name: string; cover_url: string; release_date: string; genre: string; track_ids: string[]; created_at: string; updated_at: string; }
export interface CreateAlbumRequest { title: string; artist_id: string; artist_name: string; cover_url?: string; release_date: string; genre?: string; track_ids?: string[]; }
export interface UpdateAlbumRequest { title?: string; cover_url?: string; release_date?: string; genre?: string; }
export async function getAllAlbums(): Promise<Album[]> { return request<Album[]>("/albums"); }
export async function getAlbum(id: string): Promise<Album> { return request<Album>(`/albums/${encodeURIComponent(id)}`); }
export async function getAlbumsByArtist(artistId: string): Promise<Album[]> { return request<Album[]>(`/albums/artist/${encodeURIComponent(artistId)}`); }
export async function createAlbum(data: CreateAlbumRequest, token?: string): Promise<Album> {
  return requestWithAuth<Album>("/albums", { method: "POST", body: JSON.stringify(data) }, token);
}
export async function updateAlbum(id: string, data: UpdateAlbumRequest, token?: string): Promise<Album> {
  return requestWithAuth<Album>(`/albums/${encodeURIComponent(id)}`, { method: "PUT", body: JSON.stringify(data) }, token);
}
export async function deleteAlbum(id: string, token?: string): Promise<void> {
  return requestWithAuth<void>(`/albums/${encodeURIComponent(id)}`, { method: "DELETE" }, token);
}
export async function addTrackToAlbum(albumId: string, trackId: string, token?: string): Promise<void> {
  return requestWithAuth<void>(`/albums/${encodeURIComponent(albumId)}/tracks`, { method: "POST", body: JSON.stringify({ track_id: trackId }) }, token);
}
export async function getSavedAlbumIds(token?: string): Promise<string[]> {
  const response = await requestWithAuth<{ album_ids: string[] }>("/library/albums", {}, token);
  return response.album_ids || [];
}
export async function saveAlbum(albumId: string, token?: string): Promise<void> {
  await requestWithAuth<void>("/library/albums", { method: "POST", body: JSON.stringify({ album_id: albumId }) }, token);
}
export async function unsaveAlbum(albumId: string, token?: string): Promise<void> {
  await requestWithAuth<void>(`/library/albums/${encodeURIComponent(albumId)}`, { method: "DELETE" }, token);
}
export async function removeTrackFromAlbum(albumId: string, trackId: string, token?: string): Promise<void> {
  return requestWithAuth<void>(`/albums/${encodeURIComponent(albumId)}/tracks/${encodeURIComponent(trackId)}`, { method: "DELETE" }, token);
}
