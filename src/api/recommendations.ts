import { request } from "./client";

export interface Recommendation {
  id: string;
  title: string;
  artist: string;
  album: string;
  duration: number;
  audio_url: string;
  artist_id: string;
  reason: string;
}

export async function getRecommendations(userId: string, limit = 6): Promise<Recommendation[]> {
  return request<Recommendation[]>(`/recommendations?user_id=${encodeURIComponent(userId)}&limit=${limit}`);
}
