export type Track = {
  id: number;
  backendId?: string;
  artistId?: string;
  title: string;
  artist: string;
  album?: string;
  genre: string;
  duration: string;
  plays: string;
  likes: string;
  color: string;
  audio: string;
  cover?: string;
  hidden?: boolean;
  createdAt?: string;
};
