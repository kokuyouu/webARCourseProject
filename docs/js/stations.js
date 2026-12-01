export const stations = [
  {
    id: "power",
    marker: 73,
    name: "Питание",
    color: 0x98ffae,
    code: "PWR",
    hint: "Совмести разрыв зелёного кольца с белой риской сверху.",
    controls: ["Поворот −90°", "Поворот +90°", "Замкнуть цепь"],
  },
  {
    id: "signal",
    marker: 182,
    name: "Сигнал",
    color: 0xffbc6b,
    code: "SIG",
    hint: "Запомни порядок вспышек трёх ламп слева направо. Затем повтори его кнопками.",
    controls: ["Показать сигнал", "Лампа 1", "Лампа 2", "Лампа 3"],
  },
  {
    id: "router",
    marker: 343,
    name: "Маршрутизатор",
    color: 0x83baff,
    code: "NET",
    hint: "У белых портов сверху и справа нет связи. Поверни медную дорожку так, чтобы соединить оба порта.",
    controls: ["Повернуть дорожку", "Передать пакет"],
  },
  {
    id: "memory",
    marker: 691,
    name: "Память",
    color: 0xe5a2ff,
    code: "MEM",
    hint: "Поверни плату ребром и осмотри обратную сторону. Сколько там золотых контактов?",
    controls: ["Перевернуть плату", "2 контакта", "3 контакта", "4 контакта"],
  },
  {
    id: "core",
    marker: 916,
    name: "Ядро",
    color: 0xff8076,
    code: "CPU",
    hint: "Один из трёх кристаллов пульсирует. Выбери его канал, чтобы изолировать сбой. Каналы идут слева направо.",
    controls: ["Канал 1", "Канал 2", "Канал 3"],
  },
];
const randomIndex = (count) => Math.floor(Math.random() * count);

export function initial(id) {
  switch (id) {
    case "power":
    case "router":
      return { angle: 1 + randomIndex(3) };
    case "memory":
      return { flipped: false, contacts: 2 + randomIndex(3) };
    case "core":
      return { channel: randomIndex(3) };
    case "signal":
      return {
        pulses: [],
        sequence: Array.from({ length: 4 }, () => randomIndex(3)),
        playback: -1,
        playing: false,
        shown: false,
      };
  }
}
export function act(id, action, state) {
  switch (id) {
    case "power":
      if (action === 2) return state.angle === 0 ? "win" : "miss";
      state.angle = (state.angle + (action === 1 ? 1 : 3)) % 4;
      break;
    case "router":
      if (action === 1) return state.angle === 0 ? "win" : "miss";
      state.angle = (state.angle + 1) % 4;
      break;
    case "memory":
      if (action === 0) state.flipped = !state.flipped;
      else return action + 1 === state.contacts && state.flipped ? "win" : "miss";
      break;
    case "core":
      return action === state.channel ? "win" : "miss";
    case "signal":
      if (action === 0) return "play";
      if (!state.shown || state.playing) return "wait";
      if (action - 1 !== state.sequence[state.pulses.length]) {
        state.pulses = [];
        return "miss";
      }
      state.pulses.push(action - 1);
      return state.pulses.length === state.sequence.length ? "win" : "next";
  }
  return "change";
}
