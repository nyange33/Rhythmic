import { useCallback, useEffect, useRef, useState } from "react";
import { AudioEngine } from "../audio/audioEngine";
import type { Track } from "../types/track";

export type RepeatMode = "off" | "all" | "one";

function readVolume() {
  const value = Number(localStorage.getItem("rhythmic-volume"));
  return Number.isFinite(value) && value >= 0 && value <= 1 ? value : 0.65;
}

function readAudibleVolume() {
  const value = Number(localStorage.getItem("rhythmic-audible"));
  return Number.isFinite(value) && value > 0 && value <= 1 ? value : 0.65;
}

function readRepeatMode(): RepeatMode {
  const value = localStorage.getItem("rhythmic-repeat");
  return value === "all" || value === "one" ? value : "off";
}

function readQueue() {
  try {
    const parsed = JSON.parse(localStorage.getItem("rhythmic-queue") || "null");
    return Array.isArray(parsed) ? parsed.filter((id): id is number => typeof id === "number") : null;
  } catch {
    return null;
  }
}

export function useAudioPlayer(tracks: Track[]) {
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const engineRef = useRef<AudioEngine | null>(null);
  const [engine, setEngine] = useState<AudioEngine | null>(null);
  const [playingId, setPlayingId] = useState<number | null>(null);
  const [currentId, setCurrentId] = useState<number | null>(null);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(0);
  const [volume, setVolumeState] = useState(readVolume);
  const [shuffle, setShuffle] = useState(() => localStorage.getItem("rhythmic-shuffle") === "1");
  const [repeatMode, setRepeatMode] = useState<RepeatMode>(readRepeatMode);
  const [error, setError] = useState<string | null>(null);
  const currentIdRef = useRef<number | null>(null);
  const tracksRef = useRef(tracks);
  const queueRef = useRef<number[] | null>(readQueue());
  const blobUrlRef = useRef<string | null>(null);
  const advanceRef = useRef<() => void>(() => {});
  const [queueIds, setQueueIds] = useState<number[] | null>(readQueue);
  const shuffleRef = useRef(false);
  const repeatRef = useRef<RepeatMode>("off");
  const audibleVolumeRef = useRef(readAudibleVolume());
  const restoredRef = useRef(false);
  const loadAndPlayRef = useRef<(track: Track) => Promise<void>>(async () => {});
  tracksRef.current = tracks;
  shuffleRef.current = shuffle;
  repeatRef.current = repeatMode;

  const ensureAudio = useCallback(() => {
    if (!audioRef.current) {
      const audio = new Audio();
      audio.preload = "metadata";
      audio.crossOrigin = "anonymous";
      audioRef.current = audio;
      engineRef.current = new AudioEngine();
      setEngine(engineRef.current);
    }
    return audioRef.current;
  }, []);

  const sourceFor = useCallback(async (track: Track) => {
    if (blobUrlRef.current) {
      URL.revokeObjectURL(blobUrlRef.current);
      blobUrlRef.current = null;
    }
    if (!track.hidden) return track.audio;
    const token = localStorage.getItem("token");
    if (!token) throw new Error("This track is hidden.");
    const response = await fetch(track.audio, { headers: { Authorization: `Bearer ${token}` } });
    if (!response.ok) throw new Error("This track is hidden.");
    const url = URL.createObjectURL(await response.blob());
    blobUrlRef.current = url;
    return url;
  }, []);

  const loadAndPlay = useCallback(async (track: Track) => {
    const audio = ensureAudio();
    try {
      setError(null);
      const src = await sourceFor(track);
      const absolute = src.startsWith("blob:") ? src : new URL(src, window.location.origin).href;
      if (audio.src !== absolute) {
        audio.src = src;
        audio.load();
      } else if (audio.ended) {
        audio.currentTime = 0;
      }
      await engineRef.current!.connect(audio);
      engineRef.current!.setVolume(volume);
      await audio.play();
      setCurrentId(track.id);
      currentIdRef.current = track.id;
      setPlayingId(track.id);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not play audio.");
      setPlayingId(null);
    }
  }, [ensureAudio, sourceFor, volume]);

  const rememberQueue = useCallback((nextQueue?: number[]) => {
    if (!nextQueue?.length) return;
    queueRef.current = nextQueue;
    setQueueIds(nextQueue);
    localStorage.setItem("rhythmic-queue", JSON.stringify(nextQueue));
  }, []);

  const clearQueue = useCallback(() => {
    queueRef.current = null;
    setQueueIds(null);
    localStorage.removeItem("rhythmic-queue");
  }, []);

  const reorderQueue = useCallback((fromId: number, toId: number) => {
    const source = [...(queueRef.current ?? [])];
    const from = source.indexOf(fromId);
    const to = source.indexOf(toId);
    if (from < 0 || to < 0 || from === to) return;
    const [item] = source.splice(from, 1);
    source.splice(to, 0, item);
    queueRef.current = source;
    setQueueIds(source);
    localStorage.setItem("rhythmic-queue", JSON.stringify(source));
  }, []);

  const removeFromQueue = useCallback((id: number) => {
    const next = (queueRef.current ?? []).filter((item) => item !== id);
    if (!next.length) {
      queueRef.current = null;
      setQueueIds(null);
      localStorage.removeItem("rhythmic-queue");
    } else {
      queueRef.current = next;
      setQueueIds(next);
      localStorage.setItem("rhythmic-queue", JSON.stringify(next));
    }
    if (currentIdRef.current === id) advanceRef.current();
  }, []);

  const playTrack = useCallback(async (track: Track, queueIds?: number[]) => {
    rememberQueue(queueIds);
    const audio = ensureAudio();
    if (playingId === track.id && !audio.paused) {
      audio.pause();
      setPlayingId(null);
      return;
    }
    if (playingId === track.id && audio.paused && audio.src) {
      try {
        await engineRef.current?.resume();
        await audio.play();
        setCurrentId(track.id);
        currentIdRef.current = track.id;
        setPlayingId(track.id);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Could not resume audio.");
      }
      return;
    }
    await loadAndPlay(track);
  }, [ensureAudio, loadAndPlay, playingId, rememberQueue]);

  const togglePlay = useCallback(async (track: Track) => {
    await playTrack(track);
  }, [playTrack]);

  const seek = useCallback((percent: number) => {
    const audio = audioRef.current;
    if (!audio || !Number.isFinite(audio.duration)) return;
    audio.currentTime = (percent / 100) * audio.duration;
    setCurrentTime(audio.currentTime);
  }, []);

  const setVolume = useCallback((percent: number) => {
    const normalized = Math.max(0, Math.min(1, percent / 100));
    if (normalized > 0) {
      audibleVolumeRef.current = normalized;
      localStorage.setItem("rhythmic-audible", String(normalized));
    }
    setVolumeState(normalized);
    localStorage.setItem("rhythmic-volume", String(normalized));
    engineRef.current?.setVolume(normalized);
  }, []);

  const toggleMute = useCallback(() => {
    setVolumeState((current) => {
      const next = current > 0 ? 0 : audibleVolumeRef.current || 0.65;
      localStorage.setItem("rhythmic-volume", String(next));
      engineRef.current?.setVolume(next);
      return next;
    });
  }, []);

  const activeList = useCallback(() => {
    const catalog = tracksRef.current.filter((track) => !track.hidden);
    const ids = queueRef.current;
    if (!ids?.length) return catalog.length ? catalog : tracksRef.current;
    const byId = new Map(tracksRef.current.map((track) => [track.id, track]));
    const queued = ids.map((id) => byId.get(id)).filter((track): track is Track => Boolean(track));
    return queued.length ? queued : catalog;
  }, []);

  const pickTrack = useCallback((step: 1 | -1, fromEnded: boolean) => {
    const list = activeList();
    if (!list.length) return null;
    const currentIndex = list.findIndex((track) => track.id === currentIdRef.current);
    const current = currentIndex >= 0 ? list[currentIndex] : null;
    if (fromEnded && repeatRef.current === "one" && current) return current;
    if (shuffleRef.current) {
      const pool = list.filter((track) => track.id !== current?.id);
      if (!pool.length) return repeatRef.current === "off" && fromEnded ? null : current;
      return pool[Math.floor(Math.random() * pool.length)];
    }
    if (currentIndex < 0) return list[0];
    const nextIndex = currentIndex + step;
    if (nextIndex >= 0 && nextIndex < list.length) return list[nextIndex];
    if (fromEnded && repeatRef.current === "off") return null;
    return list[(nextIndex + list.length) % list.length];
  }, [activeList]);

  const next = useCallback(async () => {
    const track = pickTrack(1, false);
    if (track) await loadAndPlayRef.current(track);
  }, [pickTrack]);
  advanceRef.current = () => { void next(); };

  const previous = useCallback(async () => {
    const audio = audioRef.current;
    if (audio && audio.currentTime > 3 && !shuffleRef.current) {
      audio.currentTime = 0;
      return;
    }
    const track = pickTrack(-1, false);
    if (track) await loadAndPlayRef.current(track);
  }, [pickTrack]);

  const toggleShuffle = useCallback(() => {
    setShuffle((value) => {
      localStorage.setItem("rhythmic-shuffle", value ? "0" : "1");
      return !value;
    });
  }, []);

  const cycleRepeat = useCallback(() => {
    setRepeatMode((value) => {
      const next = value === "off" ? "all" : value === "all" ? "one" : "off";
      localStorage.setItem("rhythmic-repeat", next);
      return next;
    });
  }, []);

  loadAndPlayRef.current = loadAndPlay;

  useEffect(() => {
    const audio = ensureAudio();
    let savedAt = 0;
    const persistPlayback = () => {
      if (currentIdRef.current == null) return;
      localStorage.setItem("rhythmic-last-track", String(currentIdRef.current));
      localStorage.setItem("rhythmic-last-time", String(audio.currentTime || 0));
    };
    const onTime = () => {
      setCurrentTime(audio.currentTime);
      const now = performance.now();
      if (now - savedAt > 2000) {
        savedAt = now;
        persistPlayback();
      }
    };
    const onMetadata = () => setDuration(audio.duration || 0);
    const onEnded = () => {
      const track = pickTrack(1, true);
      if (!track) {
        setPlayingId(null);
        return;
      }
      void loadAndPlayRef.current(track);
    };
    const onError = () => setError("Audio file could not be loaded. Check public/music and the filename.");

    audio.addEventListener("timeupdate", onTime);
    audio.addEventListener("loadedmetadata", onMetadata);
    audio.addEventListener("ended", onEnded);
    audio.addEventListener("pause", persistPlayback);
    audio.addEventListener("error", onError);
    window.addEventListener("pagehide", persistPlayback);
    return () => {
      persistPlayback();
      audio.removeEventListener("timeupdate", onTime);
      audio.removeEventListener("loadedmetadata", onMetadata);
      audio.removeEventListener("ended", onEnded);
      audio.removeEventListener("pause", persistPlayback);
      audio.removeEventListener("error", onError);
      window.removeEventListener("pagehide", persistPlayback);
      audio.pause();
      engineRef.current?.destroy();
      audioRef.current = null;
      if (blobUrlRef.current) URL.revokeObjectURL(blobUrlRef.current);
    };
  }, [ensureAudio]);

  useEffect(() => {
    if (restoredRef.current || !tracks.some((track) => track.backendId)) return;
    const id = Number(localStorage.getItem("rhythmic-last-track"));
    const track = tracks.find((item) => item.id === id);
    if (!track?.audio) return;
    restoredRef.current = true;
    const time = Number(localStorage.getItem("rhythmic-last-time")) || 0;
    const audio = ensureAudio();
    void sourceFor(track).then((src) => {
      if (currentIdRef.current !== track.id) return;
      audio.src = src;
      audio.load();
    }).catch(() => {});
    const applyTime = () => {
      if (time > 1 && Number.isFinite(audio.duration) && time < audio.duration - 0.5) {
        audio.currentTime = time;
        setCurrentTime(time);
      }
    };
    audio.addEventListener("loadedmetadata", applyTime, { once: true });
    setCurrentId(track.id);
    currentIdRef.current = track.id;
    engineRef.current?.setVolume(volume);
  }, [tracks, ensureAudio, sourceFor, volume]);

  return {
    audioRef,
    engine,
    playingId,
    currentId,
    currentTime,
    duration,
    volume,
    error,
    isPlaying: playingId !== null,
    playTrack,
    togglePlay,
    seek,
    setVolume,
    toggleMute,
    next,
    previous,
    shuffle,
    repeatMode,
    toggleShuffle,
    cycleRepeat,
    queueIds,
    clearQueue,
    removeFromQueue,
    reorderQueue,
  };
}
