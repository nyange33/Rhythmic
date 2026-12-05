import { request, requestWithAuth } from "./client";

export interface Comment {
  id: string;
  user_id: string;
  username: string;
  track_id: string;
  text: string;
  created_at: string;
}

export interface CreateCommentRequest {
  track_id: string;
  text: string;
}

const storageKey = (trackId: string) => `rhythmic-track-comments:${trackId}`;

function readLocal(trackId: string): Comment[] {
  try {
    const value = JSON.parse(localStorage.getItem(storageKey(trackId)) || "[]");
    return Array.isArray(value) ? value : [];
  } catch {
    return [];
  }
}

function writeLocal(trackId: string, comments: Comment[]) {
  localStorage.setItem(storageKey(trackId), JSON.stringify(comments));
}

export async function getTrackComments(trackId: string): Promise<Comment[]> {
  try {
    const comments = await request<Comment[]>(`/tracks/${encodeURIComponent(trackId)}/comments`);
    return Array.isArray(comments) ? comments : [];
  } catch {
    return readLocal(trackId);
  }
}

export async function createComment(data: CreateCommentRequest, token?: string, user?: { id: string; username: string }): Promise<Comment> {
  try {
    return await requestWithAuth<Comment>(`/tracks/${encodeURIComponent(data.track_id)}/comments`, {
      method: "POST",
      body: JSON.stringify({ text: data.text }),
    }, token);
  } catch (error) {
    if (!user) throw error;
    const comment: Comment = {
      id: crypto.randomUUID(),
      user_id: user.id,
      username: user.username,
      track_id: data.track_id,
      text: data.text,
      created_at: new Date().toISOString(),
    };
    writeLocal(data.track_id, [comment, ...readLocal(data.track_id)]);
    return comment;
  }
}

export async function deleteComment(commentId: string, trackId: string, token?: string): Promise<void> {
  try {
    await requestWithAuth<void>(`/comments/${encodeURIComponent(commentId)}`, { method: "DELETE" }, token);
  } catch {
    writeLocal(trackId, readLocal(trackId).filter((comment) => comment.id !== commentId));
  }
}
