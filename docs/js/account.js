import { apiBase } from "../config.js";
export const configured = Boolean(apiBase);
let access = "";
export let username = "";
let refreshing;
async function request(path, method = "GET", body, bearer = "") {
  const headers = {};
  if (body) headers["Content-Type"] = "application/json";
  if (bearer) headers.Authorization = "Bearer " + bearer;
  const response = await fetch(apiBase + path, {
    method,
    credentials: "include",
    headers,
    body: body ? JSON.stringify(body) : undefined,
    signal: AbortSignal.timeout(12000),
  });
  if (!response.ok) {
    const message =
      {
        400: "Проверь введённые данные.",
        401: "Войди в аккаунт ещё раз.",
        409: "Это имя уже занято.",
        429: "Слишком много попыток. Попробуй позже.",
      }[response.status] || "Сервер не смог обработать запрос.";
    throw Object.assign(new Error(message), { status: response.status });
  }
  return response.status === 204 ? null : response.json();
}
function setSession(data) {
  access = data.accessToken;
  username = data.username;
}
export function refresh() {
  if (!refreshing)
    refreshing = request("/auth/refresh", "POST")
      .then(setSession)
      .finally(() => {
        refreshing = null;
      });
  return refreshing;
}
export async function login(register, name, password) {
  setSession(
    await request("/auth/" + (register ? "register" : "login"), "POST", {
      username: name,
      password,
    }),
  );
}
export async function logout() {
  await request("/auth/logout", "POST");
  username = "";
  access = "";
}
export async function progress(method = "GET", id = "") {
  const path = "/progress" + (id ? "/stations/" + encodeURIComponent(id) : "");
  try {
    return await request(path, method, null, access);
  } catch (e) {
    if (e.status !== 401) throw e;
    await refresh();
    return request(path, method, null, access);
  }
}
