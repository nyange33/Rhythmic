import { request, requestWithAuth } from "./client";

export interface ListeningHistoryItem {
  track_id: string;
  played_at: string;
}

export async function getListeningHistory(token?: string): Promise<ListeningHistoryItem[]> {
  return requestWithAuth<ListeningHistoryItem[]>("/history?limit=20", {}, token);
}

export async function addListeningHistory(trackId: string, token?: string): Promise<void> {
  await requestWithAuth<void>("/history", {
    method: "POST",
    body: JSON.stringify({ track_id: trackId }),
  }, token);
}

export async function recordTrackPlay(trackId: string): Promise<void> {
  await request<void>(`/tracks/${encodeURIComponent(trackId)}/play`, { method: "POST" });
}
