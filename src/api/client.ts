const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL || "http://localhost:8090/api").replace(/\/$/, "");

export function requireAuthToken(token?: string): string {
  const resolved = token || (typeof window !== "undefined" ? localStorage.getItem("token") : null);
  if (!resolved) throw new Error("Для этого действия необходимо войти в аккаунт.");
  return resolved;
}

async function parseResponse<T>(response: Response): Promise<T> {
  const contentType = response.headers.get("content-type") || "";
  const payload = contentType.includes("application/json")
    ? await response.json().catch(() => null)
    : await response.text().catch(() => "");

  if (!response.ok) {
    const message = payload && typeof payload === "object" && "error" in payload
      ? String(payload.error)
      : typeof payload === "string" && payload
        ? payload
        : `Запрос завершился ошибкой (${response.status}).`;
    if (response.status === 401 && typeof window !== "undefined") {
      localStorage.removeItem("token");
      localStorage.removeItem("user");
    }
    throw new Error(message);
  }

  if (response.status === 204 || response.headers.get("content-length") === "0") return undefined as T;
  return payload as T;
}

export async function request<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
  const headers = new Headers(options.headers);
  if (options.body && !(options.body instanceof FormData) && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  const response = await fetch(`${API_BASE_URL}${endpoint}`, {
    ...options,
    headers,
    credentials: "same-origin",
  });
  return parseResponse<T>(response);
}

export async function requestWithAuth<T>(endpoint: string, options: RequestInit = {}, token?: string): Promise<T> {
  const headers = new Headers(options.headers);
  headers.set("Authorization", `Bearer ${requireAuthToken(token)}`);
  return request<T>(endpoint, { ...options, headers });
}
