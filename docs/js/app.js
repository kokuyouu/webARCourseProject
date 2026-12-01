import { stations, initial, act } from "./stations.js";
import { Scanner } from "./scanner.js";
import { Display } from "./scene.js";
import * as account from "./account.js";

const el = (id) => document.getElementById(id);
const video = document.querySelector("video"),
  key = "kontur.guest.v1";
const valid = (ids) =>
  new Set(
    stations
      .map((s) => s.id)
      .filter((id) => Array.isArray(ids) && ids.includes(id)),
  );
function newCode() {
  return String(Math.floor(Math.random() * 100000)).padStart(5, "0");
}
function loadGuest() {
  try {
    const saved = JSON.parse(localStorage.getItem(key));
    if (Array.isArray(saved) && saved.length)
      return { completed: valid(saved), code: "72946" };
    if (typeof saved?.code === "string" && /^[0-9]{5}$/.test(saved.code))
      return { completed: valid(saved.completed), code: saved.code };
  } catch {}
  return { completed: new Set(), code: newCode() };
}
let guest = loadGuest(),
  practice = new Set(),
  practiceCode = newCode(),
  remote = new Set(),
  demo = false,
  active = null,
  state = null,
  display,
  scanner;
let camera = false,
  tracked = false,
  busy = false,
  epoch = 0,
  won = false,
  toastTimer;
function notify(text) {
  el("message").textContent = text;
  clearTimeout(toastTimer);
  if (text)
    toastTimer = setTimeout(() => (el("message").textContent = ""), 6500);
}
function completed() {
  return demo ? practice : account.username ? remote : guest.completed;
}
function routeCode() {
  if (demo) return practiceCode;
  if (!account.username) return guest.code;
  let hash = 2166136261;
  for (const ch of account.username)
    hash = Math.imul(hash ^ ch.charCodeAt(0), 16777619);
  return String((hash >>> 0) % 100000).padStart(5, "0");
}
function route() {
  const done = completed();
  const fragments = routeCode();
  el("count").textContent = (demo ? "Демо · " : "") + done.size + " / 5";
  el("profile").textContent = account.username || "Профиль";
  el("coreStatus").textContent =
    done.size === 5 ? "Ядро готово к запуску" : "Ядро отключено";
  const nodes = stations.map((s, i) => {
    const b = document.createElement("button");
    b.className = "row" + (done.has(s.id) ? " done" : "");
    b.innerHTML =
      '<span class="station-code">' +
      s.code +
      "</span><b>" +
      s.name +
      "</b><span>" +
      (done.has(s.id)
        ? "Ключ " + fragments[i] + " ✓"
        : demo
          ? "Открыть →"
          : "Найти метку ↗") +
      "</span>";
    b.onclick = () => (demo ? startDemo(s) : startCamera(s));
    return b;
  });
  if (done.size === 5) {
    const b = document.createElement("button");
    b.className = "primary";
    b.textContent = "Запуск ядра →";
    b.onclick = () => finale();
    nodes.push(b);
  }
  el("route").replaceChildren(...nodes);
}
function back() {
  if (busy) return;
  epoch++;
  camera = false;
  tracked = false;
  scanner?.stop();
  active = null;
  state = null;
  won = false;
  el("home").hidden = false;
  el("game").hidden = true;
  el("game").classList.remove("cam");
  if (display) {
    display.move(el("heroScene"));
    display.set("hero", 0xcbfa70, {});
    display.preview();
  }
  route();
  notify("");
}
function enter() {
  epoch++;
  won = false;
  el("home").hidden = true;
  el("game").hidden = false;
  notify("");
  el("game").classList.toggle("cam", camera);
  el("mode").textContent = demo ? "Деморежим" : "Камера";
  display.move(el("viewport"));
  display.preview();
  el("back").disabled = false;
}
function controls() {
  if (!active) return;
  const solved = completed().has(active.id);
  const labels = solved
    ? ["К маршруту"]
    : won
      ? ["Повторить сохранение"]
      : active.controls;
  el("controls").replaceChildren(
    ...labels.map((label, i) => {
      const b = document.createElement("button");
      b.textContent = label;
      b.disabled =
        busy ||
        (!solved && !won && camera && !tracked) ||
        Boolean(state?.playing);
      b.onclick = () => (solved ? back() : won ? saveWin() : action(i));
      return b;
    }),
  );
  if (solved)
    el("hint").textContent =
      "Модуль восстановлен. Фрагмент ключа — " +
      routeCode()[stations.indexOf(active)] +
      ".";
}
function station(s) {
  active = s;
  won = false;
  state = initial(s.id);
  epoch++;
  el("stationCode").textContent = s.code;
  el("station").textContent = s.name;
  el("hint").textContent = s.hint;
  display.set(s.id, s.color, state);
  controls();
}
function startDemo(s) {
  camera = false;
  demo = true;
  enter();
  station(s);
  el("tracking").textContent = "Стенд без камеры";
}
async function startCamera(preferred) {
  demo = false;
  camera = true;
  tracked = false;
  active = null;
  enter();
  const startEpoch = epoch;
  display.anchor.visible = false;
  el("station").textContent = preferred?.name || "Поиск станции";
  el("hint").textContent =
    "Наведи камеру на карточку целиком. Оставь в кадре белое поле вокруг квадрата.";
  el("stationCode").textContent = "Сканер";
  el("tracking").textContent = "Ожидание камеры";
  el("controls").replaceChildren();
  try {
    await scanner.start();
  } catch (e) {
    if (!camera || startEpoch !== epoch) return;
    back();
    notify(
      e.name === "NotAllowedError"
        ? "Доступ к камере закрыт. Разреши камеру в браузере или открой деморежим."
        : "Камера недоступна. Проверь устройство или открой деморежим.",
    );
  }
}
function marker(id, pose, w, h, f) {
  if (!camera || busy) return;
  const s = stations.find((x) => x.marker === id);
  const before = tracked;
  tracked = Boolean(s);
  if (!s) {
    display.anchor.visible = false;
    el("tracking").textContent = "Ищу метку";
    if (state?.playing) {
      epoch++;
      state.playing = false;
      state.shown = false;
      state.playback = -1;
    }
  } else {
    if (active !== s) station(s);
    display.pose(pose, w, h, f);
    el("tracking").textContent = "Метка " + s.code;
  }
  if (before !== tracked) controls();
}
async function action(i) {
  const result = act(active.id, i, state);
  if (result === "win") {
    won = true;
    await saveWin();
    return;
  }
  if (result === "play") {
    const local = epoch;
    state.playing = true;
    state.pulses = [];
    controls();
    for (const lamp of state.sequence) {
      if (local !== epoch) return;
      state.playback = lamp;
      el("hint").textContent = "Вспышка · лампа " + (lamp + 1);
      await new Promise((r) => setTimeout(r, 550));
      if (local !== epoch) return;
      state.playback = -1;
      el("hint").textContent = "·";
      await new Promise((r) => setTimeout(r, 210));
    }
    if (local !== epoch) return;
    state.playing = false;
    state.shown = true;
    controls();
    el("hint").textContent = "Повтори четыре вспышки.";
    return;
  }
  if (result === "next") notify("Верно · " + state.pulses.length + " из 4");
  if (result === "miss")
    notify("Пока не совпало. Осмотри модуль и попробуй ещё раз.");
  if (result === "wait") notify("Сначала нажми «Показать сигнал».");
}
async function saveWin() {
  if (busy) return;
  busy = true;
  el("back").disabled = true;
  controls();
  try {
    if (!demo && account.username) {
      remote = valid((await account.progress("PUT", active.id)).completed);
    } else if (demo) {
      practice.add(active.id);
    } else {
      const latest = loadGuest();
      latest.completed.add(active.id);
      localStorage.setItem(
        key,
        JSON.stringify({ completed: [...latest.completed], code: latest.code }),
      );
      guest = latest;
    }
    notify(
      completed().size === 5
        ? "Все пять модулей готовы. Вернись к маршруту для запуска ядра."
        : "Модуль восстановлен",
    );
  } catch {
    notify("Ответ верный, но прогресс не сохранился. Повтори сохранение.");
  } finally {
    busy = false;
    el("back").disabled = false;
    controls();
  }
}
function finale() {
  camera = false;
  enter();
  active = null;
  display.set("hero", 0xa5b3a4, {});
  el("tracking").textContent = "Терминал запуска";
  el("stationCode").textContent = "CPU";
  el("station").textContent = "Ключ перезапуска";
  el("hint").textContent =
    "Введи пять фрагментов по порядку станций в маршруте.";
  const input = document.createElement("input");
  input.maxLength = 5;
  input.inputMode = "numeric";
  input.setAttribute("aria-label", "Ключ перезапуска");
  const b = document.createElement("button");
  b.textContent = "Запустить ядро";
  b.onclick = () => {
    if (input.value !== routeCode())
      return notify("Ключ не совпал. Сверь порядок фрагментов.");
    notify("");
    display.set("final", 0x72ffac, {});
    el("station").textContent = "Система восстановлена";
    el("hint").textContent = "Все пять подсистем фестиваля вернулись в сеть.";
    el("controls").replaceChildren();
  };
  el("controls").replaceChildren(input, b);
}
function profile() {
  el("fields").hidden = !account.configured || Boolean(account.username);
  el("logout").hidden = !account.username;
  el("userStatus").textContent = account.username
    ? "Аккаунт " + account.username
    : account.configured
      ? "После входа станции сохраняются в профиль. Гостевой маршрут хранится отдельно."
      : "Гостевой маршрут сохраняется на этом устройстве. Сервер аккаунтов пока не подключён.";
  el("authError").textContent = "";
  if (!el("account").open) el("account").showModal();
}
const sleepUI = (v) => {
  busy = v;
  el("profile").disabled = v;
  el("reset").disabled = v;
};
el("authForm").onsubmit = async (e) => {
  e.preventDefault();
  if (busy) return;
  sleepUI(true);
  try {
    await account.login(
      e.submitter.value === "register",
      el("name").value,
      el("pass").value,
    );
    remote = valid((await account.progress()).completed);
    el("pass").value = "";
    demo = false;
    el("account").close();
    back();
    notify("Прогресс профиля загружен");
  } catch (e) {
    profile();
    el("authError").textContent = e.message;
  } finally {
    sleepUI(false);
    route();
  }
};
el("logout").onclick = async () => {
  if (busy) return;
  sleepUI(true);
  try {
    await account.logout();
    remote = new Set();
    demo = false;
    profile();
  } catch (e) {
    el("authError").textContent = e.message;
  } finally {
    sleepUI(false);
    back();
  }
};
el("close").onclick = () => el("account").close();
el("profile").onclick = () => {
  if (busy) return;
  if (!el("game").hidden) back();
  profile();
};
el("reset").onclick = async () => {
  if (
    !confirm(
      "Сбросить прохождение " +
        (demo
          ? "деморежима"
          : account.username
            ? "профиля"
            : "на этом устройстве") +
        "?",
    )
  )
    return;
  sleepUI(true);
  try {
    if (demo) {
      practice.clear();
      practiceCode = newCode();
    } else if (account.username)
      remote = valid((await account.progress("DELETE")).completed);
    else {
      localStorage.removeItem(key);
      guest = { completed: new Set(), code: newCode() };
    }
    route();
  } catch {
    notify("Не удалось сбросить прогресс.");
  } finally {
    sleepUI(false);
  }
};
el("demo").onclick = () => {
  demo = true;
  startDemo(stations.find((s) => !practice.has(s.id)) || stations[0]);
};
el("scan").onclick = () => startCamera();
el("back").onclick = back;
document.addEventListener("visibilitychange", () => {
  if (document.hidden && camera && !busy) {
    back();
    notify("Камера остановлена. Для продолжения снова открой сканер.");
  }
});
async function boot() {
  try {
    display = new Display(el("heroScene"));
    display.preview();
    scanner = new Scanner(video, el("viewport"), marker);
    scanner.ids = new Set(stations.map((s) => s.marker));
  } catch {
    el("scan").disabled = true;
    el("demo").disabled = true;
    el("route").inert = true;
    notify(
      "Браузеру нужен WebGL 2. Включи аппаратное ускорение или открой сайт в другом браузере.",
    );
  }
  route();
  if (account.configured) {
    document.querySelector("main").inert = true;
    el("profile").disabled = true;
    try {
      await account.refresh();
      remote = valid((await account.progress()).completed);
    } catch (e) {
      if (e.status !== 401)
        notify(
          "Сервис аккаунта недоступен. Проверь соединение для игры в профиле.",
        );
    } finally {
      document.querySelector("main").inert = false;
      el("profile").disabled = false;
      route();
    }
  }
}
boot();
