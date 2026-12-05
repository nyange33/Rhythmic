export type Language = "ru" | "en";

const translations: Record<string, string> = {
  "Home": "Главная",
  "Explore": "Обзор",
  "Notifications": "Уведомления",
  "Library": "Медиатека",
  "Playlists / albums": "Плейлисты / альбомы",
  "Liked tracks": "Любимые треки",
  "Listening history": "История прослушиваний",
  "Discover": "Открывайте",
  "Your music": "Ваша музыка",
  "Upload music": "Загрузить музыку",
  "Share your sound with the world.": "Поделитесь своей музыкой с миром.",
  "Upload track / album": "Загрузить трек / альбом",
  "Artist accounts can publish music.": "Публиковать музыку могут аккаунты артистов.",
  "View profile": "Открыть профиль",
  "Sign in": "Войти",
  "Sign up": "Регистрация",
  "Sign out": "Выйти",
  "Switch theme": "Сменить тему",
  "Find the sound that feels like yours.": "Найдите звук, который станет вашим.",
  "Switch to dark theme": "Включить тёмную тему",
  "Switch to light theme": "Включить светлую тему",
  "Your favorites": "Ваши любимые треки",
  "Recently added": "Недавно добавленные",
  "Create playlist": "Создать плейлист",
  "Playlists & albums": "Плейлисты и альбомы",
  "Organize your sound": "Соберите свою музыку",
  "Open collection": "Открыть подборку",
  "Remove from playlist": "Убрать из плейлиста",
  "This playlist is waiting for a soundtrack": "Этот плейлист ждёт свою музыку",
  "Add tracks from the catalog below.": "Добавьте треки из каталога ниже.",
  "У артиста пока нет опубликованных треков.": "This artist has not published any tracks yet.",
  "В этом альбоме пока нет треков": "There are no tracks in this album yet",
  "Треки появятся здесь после публикации альбома.": "Tracks will appear here after the album is published.",
  "Альбом не найден.": "Album not found.",
  "Пока ничего нет": "Nothing here yet",
  "Найти музыку": "Find music",
  "Пока нет плейлистов или альбомов. Создай первый.": "No playlists or albums yet. Create the first one.",
  "Треки, которые ты отметил сердечком. Избранное синхронизируется с аккаунтом.": "Tracks you marked with a heart. Your favorites sync with your account.",
  "Нажми на сердечко рядом с треком, чтобы добавить его сюда.": "Tap the heart next to a track to add it here.",
  "Вся музыка в одном месте — избранное, плейлисты и альбомы.": "All your music in one place — favorites, playlists and albums.",
  "Новые релизы появятся здесь": "New releases will appear here",
  "Новые релизы артистов, на которых ты подписан, появятся здесь.": "New releases from artists you follow will appear here.",
  "Когда появятся подписки на артистов и релизы, здесь можно будет увидеть их новые треки.": "Here you will see new tracks from artists you follow.",
  "Artist updates": "Обновления артистов",
  "tracks": "треков",
  "Track details": "О треке",
  "Equalizer": "Эквалайзер",
  "Real-time Web Audio EQ": "Эквалайзер Web Audio в реальном времени",
  "Comments": "Комментарии",
  "Write a comment...": "Напишите комментарий...",
  "Send": "Отправить",
  "No comments yet": "Комментариев пока нет",
  "Be the first to comment on this track.": "Оставьте первый комментарий к этому треку.",
  "Plays": "Прослушивания",
  "Likes": "Лайки",
  "History is empty": "История пуста",
  "Tracks you play will appear here.": "Здесь будут появляться прослушанные вами треки.",
  "Language": "Язык",
  "Russian": "Русский",
  "English": "Английский",
  "Back": "Назад",
  "Artist": "Артист",
  "Listener": "Слушатель",
  "Popular tracks": "Популярные треки",
  "Search tracks, artists...": "Поиск треков, артистов...",
  "Start listening": "Начать слушать",
  "Add to playlist": "Добавить в плейлист",
  "Create your first playlist": "Создайте свой первый плейлист",
  "Explore Rhythmic": "Открывай Rhythmic",
  "Find your next": "Найди своё следующее",
  "obsession.": "увлечение.",
  "tracks to discover": "треков для открытия",
  "Your next repeat": "Твой следующий повтор",
  "Explore tracks": "Обзор треков",
  "Filters": "Фильтры",
  "All sounds": "Все жанры",
  "Sort by": "Сортировать",
  "Popularity": "Популярности",
  "Track title": "Названию трека",
  "results": "результатов",
  "Nothing in this genre yet": "В этом жанре пока ничего нет",
  "Try another genre — the catalog will grow.": "Попробуй другой жанр — каталог будет пополняться.",
  "Rhythmic account": "Аккаунт Rhythmic",
  "Registration": "Регистрация",
  "Login": "Вход",
  "Создай аккаунт и собери свою музыкальную вселенную.": "Create an account and build your own musical universe.",
  "Рады снова видеть тебя. Продолжим слушать?": "Welcome back. Ready to keep listening?",
  "Login or email": "Логин или почта",
  "Your login": "Ваш логин",
  "Your login or email": "Ваш логин или почта",
  "Password": "Пароль",
  "At least 8 characters": "Не менее 8 символов",
  "I’m an artist": "Я артист",
  "Отметь, если планируешь публиковать свою музыку.": "Check this if you plan to publish your music.",
  "Please wait…": "Подождите…",
  "Create account": "Создать аккаунт",
  "Account already exists?": "Уже есть аккаунт?",
  "Нет аккаунта?": "Don't have an account?",
  "Создать аккаунт": "Create account",
  "Close": "Закрыть",
  "Find music": "Найти музыку",
  "Music for every moment": "Музыка для каждого момента",
  "Your library": "Твоя медиатека",
  "Recently played": "Недавно прослушано",
  "Listen now": "Слушать сейчас",
  "No tracks yet": "Треков пока нет",
  "No albums yet": "Альбомов пока нет",
  "No playlists yet": "Плейлистов пока нет",
  "Пока нет треков": "No tracks yet",
  "Добавь треки из каталога ниже.": "Add tracks from the catalog below.",
  "Подписаться": "Follow",
  "Отписаться": "Unfollow",
  "Подписчики": "Followers",
  "Подписки": "Following",
  "About artist": "Об артисте",
  "Artist profile": "Профиль артиста",
  "Edit": "Изменить",
  "Save": "Сохранить",
  "Cancel": "Отмена",
  "Add track": "Добавить трек",
  "No description yet.": "Описания пока нет.",
  "No bio yet.": "Информация пока не добавлена.",
  "Could not play audio.": "Не удалось воспроизвести аудио.",
  "Audio file could not be loaded. Check public/music and the filename.": "Не удалось загрузить аудиофайл. Проверьте public/music и имя файла.",
  "Artist page": "Страница артиста",
  "Play latest track": "Слушать последний трек",
  "Discography": "Дискография",
  "Latest releases": "Последние релизы",
  "albums": "альбомов",
  "releases": "релизов",
  "Open album": "Открыть альбом",
  "All playlists": "Все плейлисты",
  "Rhythmic community": "Сообщество Rhythmic",
  "Private": "Приватный",
  "Public": "Публичный",
  "Play playlist": "Слушать плейлист",
  "Share": "Поделиться",
  "The mix": "Подборка",
  "Tracks in this": "Треки в этой подборке",
  "Add tracks": "Добавить треки",
  "Выбирай треки прямо здесь — не нужно возвращаться в каталог.": "Choose tracks right here — no need to return to the catalog.",
  "Все доступные треки уже добавлены.": "All available tracks have already been added.",
  "Сохраняй подборки под настроение.": "Save collections for every mood.",
  "Новые релизы артиста появятся здесь.": "New releases from this artist will appear here.",
  "Треки, альбомы и релизы артиста на Rhythmic.": "Tracks, albums and releases by this artist on Rhythmic.",
  "Собранная вручную подборка звуков, к которым хочется возвращаться.": "A hand-picked collection of sounds to come back to.",
  "Loading comments...": "Загрузка комментариев...",
  "Delete": "Удалить",
  "Tracks in this playlist": "Треки в этом плейлисте",
  "No results": "Нет результатов",
  "Play track": "Слушать трек",
  "Like": "Нравится",
  "Liked": "В избранном",
  "Open track details": "Открыть страницу трека",
  "Change avatar": "Сменить аватар",
  "Rhythmic member": "Участник Rhythmic",
  "Cancel edit": "Отменить",
  "Edit profile": "Редактировать профиль",
  "Following": "Подписан",
  "Follow": "Подписаться",
  "Nickname": "Никнейм",
  "About": "О себе",
  "Your releases": "Ваши релизы",
  "Artist releases": "Релизы артиста",
  "Your collections": "Ваши подборки",
  "Edit about and nickname": "Изменить описание и никнейм",
  "Create playlist or album": "Создать плейлист или альбом",
  "Playlist or album": "Плейлист или альбом",
  "Name": "Название",
  "Single track": "Один трек",
  "Publishing as": "Публикуется от имени",
  "Genre": "Жанр",
  "Remove cover": "Убрать обложку",
  "Choose audio files": "Выбрать аудиофайлы",
  "Continue": "Продолжить",
  "Добавь трек или выбери файлы альбома": "Add a track or choose album files",
  "Имя артиста автоматически привязано к твоему аккаунту.": "The artist name is automatically linked to your account.",
  "Твой никнейм": "Your nickname",
  "Расскажи немного о себе": "Tell us a little about yourself",
  "Здесь пока нет опубликованных треков.": "No tracks have been published here yet.",
  "У этого артиста пока нет опубликованных альбомов.": "This artist has not published any albums yet.",
  "Плейлистов пока нет.": "No playlists yet.",
  "Пока ничего не указано.": "Nothing has been added yet.",
  "No tracks found": "Треки не найдены",
  "No albums found": "Альбомы не найдены",
  "No playlists found": "Плейлисты не найдены",
  "Save changes": "Сохранить изменения",
  "Сохранить изменения": "Save changes",
  "Отмена": "Cancel",
  "Изменить": "Edit",
  "Слушать последний трек": "Play latest track",
  "Пока нет альбомов": "No albums yet"
};

const originalText = new WeakMap<Text, { original: string; translated: string }>();
const originalAttributes = new WeakMap<Element, Map<string, { original: string; translated: string }>>();

function translatedValue(value: string, language: Language) {
  const trimmed = value.trim();
  const translation = translations[trimmed];
  if (!translation) return trimmed;
  const isRussian = /[А-Яа-яЁё]/.test(trimmed);
  if (language === "ru") return isRussian ? trimmed : translation;
  return isRussian ? translation : trimmed;
}

export function translateDom(root: ParentNode, language: Language) {
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  let node: Node | null;
  while ((node = walker.nextNode())) {
    const textNode = node as Text;
    if (!textNode.parentElement || ["SCRIPT", "STYLE", "TEXTAREA", "INPUT"].includes(textNode.parentElement.tagName)) continue;
    const state = originalText.get(textNode);
    const current = textNode.nodeValue ?? "";
    const original = state && current === state.translated ? state.original : current;
    const trimmed = original.trim();
    if (!trimmed) continue;
    const translated = translatedValue(trimmed, language);
    const leading = original.match(/^\s*/)?.[0] ?? "";
    const trailing = original.match(/\s*$/)?.[0] ?? "";
    const nextValue = `${leading}${translated}${trailing}`;
    if (current !== nextValue) textNode.nodeValue = nextValue;
    if (translated !== trimmed || state) originalText.set(textNode, { original, translated: nextValue });
  }
  const elements = root instanceof Element ? [root, ...root.querySelectorAll("*")] : Array.from((root as Document).querySelectorAll?.("*") ?? []);
  for (const element of elements) {
    for (const attribute of ["placeholder", "title", "aria-label"]) {
      const current = element.getAttribute(attribute);
      if (current == null) continue;
      let originals = originalAttributes.get(element);
      if (!originals) {
        originals = new Map<string, { original: string; translated: string }>();
        originalAttributes.set(element, originals);
      }
      const state = originals.get(attribute);
      const original = state && current === state.translated ? state.original : current;
      const translated = translatedValue(original, language);
      if (current !== translated) element.setAttribute(attribute, translated);
      if (translated !== original || state) originals.set(attribute, { original, translated });
    }
  }
}
