import { requestWithAuth } from "./client";
export interface Recommendation { id: string; title: string; artist: string; album: string; duration: number; audio_url: string; artist_id: string; reason: string; }
export async function getRecommendations(limit?: number, token?: string): Promise<Recommendation[]> {
  const params = new URLSearchParams();
  if (limit) params.set("limit", String(limit));
  const query = params.toString();
  return requestWithAuth<Recommendation[]>(`/recommendations${query ? `?${query}` : ""}`, {}, token);
}
