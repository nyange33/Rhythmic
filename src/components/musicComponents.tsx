import { createContext, useContext, useEffect, useRef, useState, type ElementType, type ReactNode } from "react";
import { Eye, EyeOff, Heart, MoreHorizontal, Pause, Play, Trash2 } from "lucide-react";
import type { Track } from "../types/track";

export type TrackMenuPlaylist = { id: number; name: string; trackIds: number[] };

type TrackMenuValue = {
  playlists: TrackMenuPlaylist[];
  onOpenTrack: (id: number) => void;
  onAddToPlaylist: (playlistId: number, trackId: number) => void;
  onCreatePlaylist: () => void;
  onDeleteTrack?: (track: Track) => void;
  onToggleHidden?: (track: Track) => void;
  canDeleteTrack?: (track: Track) => boolean;
};

const TrackMenuContext = createContext<TrackMenuValue | null>(null);

export function TrackMenuProvider({ value, children }: { value: TrackMenuValue; children: ReactNode }) {
  return <TrackMenuContext.Provider value={value}>{children}</TrackMenuContext.Provider>;
}

export function Cover({
  track,
  size = "small",
}: {
  track: Track;
  size?: "small" | "medium" | "player";
}) {
  const sizes = {
    small: "h-14 w-14 rounded-xl",
    medium: "h-20 w-20 rounded-2xl",
    player: "h-[72px] w-[72px] rounded-2xl",
  };

  const coverCandidates = [
    track.cover,
    `/covers/${track.id}.jpg`,
    `/covers/${track.id}.jpeg`,
    `/covers/${track.id}.png`,
    `/covers/${track.id}.webp`,
    `/covers/${track.id}.gif`,
  ].filter(Boolean) as string[];

  const [coverIndex, setCoverIndex] = useState(0);
  const coverSrc = coverCandidates[coverIndex];

  if (coverSrc) {
    return (
      <div className={`relative shrink-0 overflow-hidden ${sizes[size]} bg-zinc-900`}>
        <img
          src={coverSrc}
          alt={`${track.title} cover`}
          className="h-full w-full object-cover"
          onError={() => {
            setCoverIndex((index) => index + 1);
          }}
        />
      </div>
    );
  }

  return (
    <div
      className={`relative shrink-0 overflow-hidden bg-gradient-to-br ${track.color} ${sizes[size]}`}
    >
      <div className="absolute inset-0 opacity-30">
        <div className="absolute -right-5 -top-5 h-24 w-24 rounded-full border-[12px] border-black/40" />
        <div className="absolute -bottom-8 -left-3 h-24 w-24 rounded-full border-[10px] border-black/30" />
      </div>

      <div className="absolute inset-0 flex items-center justify-center">
        <div className="flex items-end gap-[3px]">
          {[12, 20, 28, 16, 34, 23, 30, 15].map((height, index) => (
            <span
              key={index}
              className="w-[3px] rounded-full bg-black/70"
              style={{ height }}
            />
          ))}
        </div>
      </div>
    </div>
  );
}

export function Waveform({
  active = false,
  compact = false,
}: {
  active?: boolean;
  compact?: boolean;
}) {
  const bars = Array.from({ length: compact ? 28 : 45 }, (_, index) => {
    const value =
      12 +
      Math.abs(Math.sin(index * 1.7)) * 18 +
      Math.abs(Math.cos(index * 0.45)) * 8;

    return Math.round(value);
  });

  return (
    <div className="flex h-10 items-center gap-[2px] overflow-hidden">
      {bars.map((height, index) => (
        <span
          key={index}
          className={`w-[2px] shrink-0 rounded-full transition-all ${
            active && index < bars.length * 0.46
              ? "bg-pink-400"
              : "bg-white/10"
          }`}
          style={{ height }}
        />
      ))}
    </div>
  );
}

export function NavItem({
  icon: Icon,
  children,
  active = false,
  onClick,
}: {
  icon: ElementType;
  children: ReactNode;
  active?: boolean;
  onClick?: () => void;
}) {
  return (
    <button
      onClick={onClick}
      className={`group flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-sm transition ${
        active
          ? "bg-pink-400/10 text-pink-300"
          : "text-zinc-500 hover:bg-white/[0.04] hover:text-white"
      }`}
    >
      <Icon
        size={18}
        className={
          active
            ? "text-pink-400"
            : "text-zinc-600 group-hover:text-zinc-300"
        }
      />
      <span>{children}</span>
    </button>
  );
}

export function TrackRow({
  track,
  active,
  liked,
  onPlay,
  onLike,
  onOpenArtist,
}: {
  track: Track;
  active: boolean;
  liked: boolean;
  onPlay: () => void;
  onLike: () => void;
  onOpenArtist?: (artistName: string) => void;
}) {
  const menu = useContext(TrackMenuContext);
  const menuRef = useRef<HTMLDivElement>(null);
  const [menuOpen, setMenuOpen] = useState(false);
  useEffect(() => {
    if (!menuOpen) return;
    const close = (event: PointerEvent) => {
      if (menuRef.current && !menuRef.current.contains(event.target as Node)) setMenuOpen(false);
    };
    document.addEventListener("pointerdown", close);
    return () => document.removeEventListener("pointerdown", close);
  }, [menuOpen]);
  return (
    <div
      className={`group grid grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-3 rounded-2xl border px-3 py-2.5 transition sm:px-4 sm:py-3 lg:grid-cols-[auto_minmax(140px,1fr)_120px_88px_88px] lg:gap-4 ${
        active
          ? "border-pink-400/20 bg-pink-400/[0.05]"
          : "border-transparent hover:border-white/[0.06] hover:bg-white/[0.025]"
      }`}
    >
      <div className="relative">
        <button onClick={onPlay} className="relative block">
          <Cover track={track} />

          <div className="absolute inset-0 flex items-center justify-center rounded-xl bg-black/45 opacity-0 transition group-hover:opacity-100">
            {active ? (
              <Pause size={18} fill="white" />
            ) : (
              <Play size={18} fill="white" />
            )}
          </div>
        </button>

      </div>

      <div className="min-w-0">
        <div className="flex items-center gap-2">
          <button type="button" onClick={() => window.dispatchEvent(new CustomEvent("rhythmic:open-track", { detail: track.id }))} className="min-w-0 truncate text-left text-sm font-semibold text-white transition hover:text-pink-300" title="Open track details">
            {track.title}
          </button>

          {active && (
            <span className="rounded-full bg-pink-400/10 px-2 py-0.5 text-[9px] font-semibold uppercase tracking-wider text-pink-400">
              Playing
            </span>
          )}
          {track.hidden && (
            <span className="rounded-full bg-white/[0.06] px-2 py-0.5 text-[9px] font-semibold uppercase tracking-wider text-zinc-500">
              Hidden
            </span>
          )}
        </div>

        {onOpenArtist ? <button type="button" onClick={() => onOpenArtist(track.artist)} className="mt-1 block max-w-full truncate text-left text-xs text-zinc-500 transition hover:text-pink-300 hover:underline focus-visible:outline-none focus-visible:text-pink-300" aria-label={`Open artist ${track.artist}`}>{track.artist}</button> : <p className="mt-1 truncate text-xs text-zinc-500">{track.artist}</p>}
      </div>

      <div className="hidden lg:block">
        <Waveform active={active} compact />
      </div>

      <div className="hidden lg:block">
        <span className="rounded-full bg-white/[0.04] px-2.5 py-1 text-[10px] text-zinc-500">
          {track.genre}
        </span>
      </div>

      <div className="flex items-center justify-end gap-3">
        <span className="text-xs text-zinc-600">{track.plays}</span>

        <button
          onClick={onLike}
          className={`transition ${
            liked
              ? "text-pink-400"
              : "text-zinc-700 hover:text-pink-400"
          }`}
        >
          <Heart size={16} fill={liked ? "currentColor" : "none"} />
        </button>

        <div ref={menuRef} className="relative">
          <button type="button" aria-label="Track menu" aria-expanded={menuOpen} onClick={() => setMenuOpen((open) => !open)} className="text-zinc-700 transition hover:text-white">
            <MoreHorizontal size={17} />
          </button>
          {menuOpen && (
            <div className="absolute bottom-8 right-0 z-50 w-48 overflow-hidden rounded-2xl border border-white/[0.08] bg-[#2b2b2b] p-1.5 shadow-2xl">
              <button type="button" onClick={() => { setMenuOpen(false); menu ? menu.onOpenTrack(track.id) : window.dispatchEvent(new CustomEvent("rhythmic:open-track", { detail: track.id })); }} className="w-full rounded-xl px-3 py-2 text-left text-xs text-zinc-300 transition hover:bg-white/[0.05] hover:text-white">Open track</button>
              {onOpenArtist && <button type="button" onClick={() => { setMenuOpen(false); onOpenArtist(track.artist); }} className="w-full rounded-xl px-3 py-2 text-left text-xs text-zinc-300 transition hover:bg-white/[0.05] hover:text-white">Open artist</button>}
              <button type="button" onClick={() => { setMenuOpen(false); onLike(); }} className="w-full rounded-xl px-3 py-2 text-left text-xs text-zinc-300 transition hover:bg-white/[0.05] hover:text-white">{liked ? "Liked" : "Like"}</button>
              {menu && menu.playlists.length > 0 && <p className="px-3 pb-1 pt-2 text-[10px] font-semibold uppercase tracking-wider text-zinc-700">Add to playlist</p>}
              {menu?.playlists.map((playlist) => (
                <button key={playlist.id} type="button" onClick={() => { setMenuOpen(false); menu.onAddToPlaylist(playlist.id, track.id); }} className="w-full rounded-xl px-3 py-2 text-left text-xs text-zinc-400 transition hover:bg-white/[0.05] hover:text-white">
                  {playlist.trackIds.includes(track.id) ? `✓ ${playlist.name}` : playlist.name}
                </button>
              ))}
              {menu && <button type="button" onClick={() => { setMenuOpen(false); menu.onCreatePlaylist(); }} className="w-full rounded-xl px-3 py-2 text-left text-xs text-pink-400 transition hover:bg-pink-400/[0.06]">+ New playlist</button>}
              {menu?.canDeleteTrack?.(track) && <div className="mt-1 flex items-center justify-end gap-1 border-t border-white/[0.05] px-1 pt-1"><button type="button" aria-label={track.hidden ? "Show track" : "Hide track"} title={track.hidden ? "Show track" : "Hide track"} onClick={() => { setMenuOpen(false); menu.onToggleHidden?.(track); }} className="rounded-lg p-2 text-zinc-400 transition hover:bg-white/[0.05] hover:text-white">{track.hidden ? <Eye size={15} /> : <EyeOff size={15} />}</button><button type="button" aria-label="Delete track" title="Delete track" onClick={() => { setMenuOpen(false); menu.onDeleteTrack?.(track); }} className="rounded-lg p-2 text-zinc-500 transition hover:bg-red-300/10 hover:text-red-300"><Trash2 size={15} /></button></div>}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

