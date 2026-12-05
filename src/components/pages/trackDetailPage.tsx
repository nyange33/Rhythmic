import { useEffect, useState, type FormEvent } from "react";
import { ArrowLeft, Heart, MessageCircle, Play, Send, Headphones } from "lucide-react";
import type { Track } from "../../types/track";
import { Cover } from "../musicComponents";
import { createComment, deleteComment, getTrackComments, type Comment } from "../../api/comments";

function formatDate(value: string) {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "" : date.toLocaleString();
}

export default function TrackDetailPage({
  track,
  liked,
  user,
  onBack,
  onPlay,
  onLike,
}: {
  track: Track;
  liked: boolean;
  user: { id: string; username: string };
  onBack: () => void;
  onPlay: () => void;
  onLike: () => void;
}) {
  const [comments, setComments] = useState<Comment[]>([]);
  const [commentText, setCommentText] = useState("");
  const [loading, setLoading] = useState(true);
  const [sending, setSending] = useState(false);
  const trackKey = track.backendId || String(track.id);

  useEffect(() => {
    let active = true;
    setLoading(true);
    getTrackComments(trackKey).then((items) => {
      if (active) setComments(items);
    }).finally(() => {
      if (active) setLoading(false);
    });
    return () => { active = false; };
  }, [trackKey]);

  const submitComment = async (event: FormEvent) => {
    event.preventDefault();
    const text = commentText.trim();
    if (!text || sending) return;
    setSending(true);
    try {
      const created = await createComment({ track_id: trackKey, text }, localStorage.getItem("token") || undefined, user);
      setComments((current) => [created, ...current]);
      setCommentText("");
    } catch (error) {
      console.error("Failed to post comment:", error);
    } finally {
      setSending(false);
    }
  };

  const removeComment = async (comment: Comment) => {
    try {
      await deleteComment(comment.id, trackKey, localStorage.getItem("token") || undefined);
      setComments((current) => current.filter((item) => item.id !== comment.id));
    } catch (error) {
      console.error("Failed to delete comment:", error);
    }
  };

  return (
    <div className="mx-auto w-full max-w-5xl px-4 py-8 sm:px-8 lg:py-12">
      <button onClick={onBack} className="mb-6 inline-flex items-center gap-2 rounded-xl px-3 py-2 text-sm text-zinc-500 transition hover:bg-white/[0.05] hover:text-white"><ArrowLeft size={17} /> Back</button>
      <section className="track-detail-panel overflow-hidden rounded-[30px] border border-pink-200/15 bg-[#252225] shadow-[0_30px_100px_rgba(0,0,0,0.28)]">
        <div className="relative overflow-hidden px-6 py-8 sm:px-10 sm:py-10">
          <div className="pointer-events-none absolute -right-20 -top-32 h-80 w-80 rounded-full bg-pink-300/10 blur-3xl" />
          <div className="relative flex flex-col gap-7 sm:flex-row sm:items-center">
            <div className="track-detail-cover mx-auto shrink-0 rounded-[26px] p-2 sm:mx-0"><Cover track={track} size="player" /><div className="hidden" /></div>
            <div className="min-w-0 flex-1 text-center sm:text-left">
              <p className="text-[10px] font-semibold uppercase tracking-[0.24em] text-pink-300">Track details</p>
              <h1 className="mt-3 break-words text-3xl font-bold tracking-tight text-white sm:text-4xl">{track.title}</h1>
              <p className="mt-2 text-base text-zinc-400">{track.artist}</p>
              <div className="mt-4 flex flex-wrap justify-center gap-2 text-xs text-zinc-400 sm:justify-start">
                <span className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1.5">{track.genre}</span>
                {track.album && <span className="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1.5">{track.album}</span>}
              </div>
              <div className="mt-6 flex flex-wrap items-center justify-center gap-3 sm:justify-start">
                <button onClick={onPlay} className="inline-flex items-center gap-2 rounded-xl bg-pink-200 px-5 py-3 text-sm font-semibold text-black transition hover:bg-pink-100"><Play size={17} fill="currentColor" /> Play track</button>
                <button onClick={onLike} className={`inline-flex items-center gap-2 rounded-xl border px-4 py-3 text-sm transition ${liked ? "border-pink-300/40 bg-pink-300/10 text-pink-200" : "border-white/10 text-zinc-300 hover:border-pink-300/30"}`}><Heart size={17} fill={liked ? "currentColor" : "none"} /> {liked ? "Liked" : "Like"}</button>
              </div>
            </div>
          </div>
          <div className="mt-8 grid grid-cols-2 gap-3 sm:max-w-sm">
            <div className="rounded-2xl border border-white/[0.07] bg-black/15 p-4"><Headphones size={18} className="text-pink-300" /><p className="mt-3 text-xl font-bold text-white">{track.plays || "0"}</p><p className="mt-1 text-xs text-zinc-500">Plays</p></div>
            <div className="rounded-2xl border border-white/[0.07] bg-black/15 p-4"><Heart size={18} className="text-pink-300" /><p className="mt-3 text-xl font-bold text-white">{track.likes || "0"}</p><p className="mt-1 text-xs text-zinc-500">Likes</p></div>
          </div>
        </div>
        <div className="border-t border-white/[0.07] bg-black/10 px-6 py-7 sm:px-10">
          <div className="mb-5 flex items-center gap-2"><MessageCircle size={19} className="text-pink-300" /><h2 className="text-lg font-semibold text-white">Comments <span className="ml-1 text-sm font-normal text-zinc-500">{comments.length}</span></h2></div>
          <form onSubmit={submitComment} className="flex flex-col gap-3 sm:flex-row">
            <input value={commentText} onChange={(event) => setCommentText(event.target.value)} maxLength={1000} placeholder="Write a comment..." className="min-w-0 flex-1 rounded-xl border border-white/10 bg-white/[0.04] px-4 py-3 text-sm text-white outline-none transition placeholder:text-zinc-600 focus:border-pink-300/50" />
            <button type="submit" disabled={!commentText.trim() || sending} className="inline-flex items-center justify-center gap-2 rounded-xl bg-pink-200 px-5 py-3 text-sm font-semibold text-black transition hover:bg-pink-100 disabled:cursor-not-allowed disabled:opacity-40"><Send size={15} /> Send</button>
          </form>
          <div className="mt-6 space-y-3">
            {loading ? <p className="py-8 text-center text-sm text-zinc-500">Loading comments...</p> : comments.length === 0 ? <div className="rounded-2xl border border-dashed border-white/10 px-4 py-10 text-center"><MessageCircle className="mx-auto text-pink-300" size={24} /><p className="mt-3 text-sm font-medium text-zinc-300">No comments yet</p><p className="mt-1 text-xs text-zinc-600">Be the first to comment on this track.</p></div> : comments.map((comment) => <article key={comment.id} className="rounded-2xl border border-white/[0.06] bg-white/[0.025] p-4"><div className="flex items-start justify-between gap-4"><div className="min-w-0"><p className="text-sm font-semibold text-white">{comment.username || "Rhythmic user"}</p><p className="mt-0.5 text-[10px] text-zinc-600">{formatDate(comment.created_at)}</p></div>{comment.user_id === user.id && <button onClick={() => void removeComment(comment)} className="text-xs text-zinc-600 transition hover:text-pink-300">Delete</button>}</div><p className="mt-3 whitespace-pre-wrap break-words text-sm leading-6 text-zinc-300">{comment.text}</p></article>)}
          </div>
        </div>
      </section>
    </div>
  );
}
