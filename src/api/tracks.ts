import { request, requestWithAuth } from "./client";
export interface Track { id: string; title: string; artist: string; album: string; duration: number; genre: string; listen_count: number; likes_count: number; audio_url: string; cover_url: string; artist_id: string; hidden?: boolean; created_at: string; }
export interface CreateTrackRequest { title: string; artist: string; album?: string; genre?: string; duration: number; audio_url: string; cover_url?: string; artist_id: string; }
export interface UpdateTrackRequest { title?: string; artist?: string; album?: string; genre?: string; duration?: number; audio_url?: string; cover_url?: string; artist_id?: string; }
export async function getAllTracks(): Promise<Track[]> { return request<Track[]>("/tracks"); }
export async function searchTracks(query: string): Promise<Track[]> { return request<Track[]>(`/tracks/search?q=${encodeURIComponent(query)}`); }
export async function getTrack(id: string): Promise<Track> { return request<Track>(`/tracks/${encodeURIComponent(id)}`); }
export async function createTrack(data: CreateTrackRequest, token?: string): Promise<Track> {
  return requestWithAuth<Track>("/tracks", { method: "POST", body: JSON.stringify(data) }, token);
}
export async function updateTrack(id: string, data: UpdateTrackRequest, token?: string): Promise<Track> {
  return requestWithAuth<Track>(`/tracks/${encodeURIComponent(id)}`, { method: "PUT", body: JSON.stringify(data) }, token);
}
export async function deleteTrack(id: string, token?: string): Promise<void> {
  return requestWithAuth<void>(`/tracks/${encodeURIComponent(id)}`, { method: "DELETE" }, token);
}
export async function setTrackHidden(id: string, hidden: boolean, token?: string): Promise<Track> {
  return requestWithAuth<Track>(`/tracks/${encodeURIComponent(id)}/visibility`, { method: "PUT", body: JSON.stringify({ hidden }) }, token);
}
export async function getMyTracks(token?: string): Promise<Track[]> {
  return requestWithAuth<Track[]>("/tracks/mine", {}, token);
}
export async function getTracksByArtist(artistId: string): Promise<Track[]> { return request<Track[]>(`/tracks/artist/${encodeURIComponent(artistId)}`); }
export interface UploadAudioResponse { audio_url: string; duration: number; }
export async function uploadAudio(file: File, token?: string): Promise<UploadAudioResponse> {
  const formData = new FormData(); formData.append("audio", file);
  return requestWithAuth<UploadAudioResponse>("/tracks/upload", { method: "POST", body: formData }, token);
}
export interface UploadCoverResponse { cover_url: string; }
export async function uploadCover(file: File, token?: string): Promise<UploadCoverResponse> {
  const formData = new FormData(); formData.append("cover", file);
  return requestWithAuth<UploadCoverResponse>("/tracks/upload-cover", { method: "POST", body: formData }, token);
}
