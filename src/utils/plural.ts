import type { Language } from "./i18n";

const forms = {
  track: ["трек", "трека", "треков", "track", "tracks"],
  result: ["результат", "результата", "результатов", "result", "results"],
  release: ["релиз", "релиза", "релизов", "release", "releases"],
  album: ["альбом", "альбома", "альбомов", "album", "albums"],
} as const;

export function pluralWord(count: number, one: string, few: string, many: string) {
  const abs = Math.abs(count);
  const n10 = abs % 10;
  const n100 = abs % 100;
  if (n10 === 1 && n100 !== 11) return one;
  if (n10 >= 2 && n10 <= 4 && (n100 < 12 || n100 > 14)) return few;
  return many;
}

export function countLabel(count: number, language: Language, kind: keyof typeof forms) {
  const [one, few, many, enOne, enMany] = forms[kind];
  const word = language === "en" ? (count === 1 ? enOne : enMany) : pluralWord(count, one, few, many);
  return `${count} ${word}`;
}

export function discoverLabel(count: number, language: Language) {
  if (language === "en") return count === 1 ? "track to discover" : "tracks to discover";
  return `${pluralWord(count, "трек", "трека", "треков")} для открытия`;
}
