const KEY_ACTIONS = {
  w: { type: "walk", quarter: 0 }, arrowup:    { type: "walk", quarter: 0 },
  d: { type: "walk", quarter: 1 }, arrowright: { type: "walk", quarter: 1 },
  s: { type: "walk", quarter: 2 }, arrowdown:  { type: "walk", quarter: 2 },
  a: { type: "walk", quarter: 3 }, arrowleft:  { type: "walk", quarter: 3 },
  q: { type: "turn", clockwise: false },
  e: { type: "turn", clockwise: true },
};

const MOVE_TICK_MS = 100;
const held = [];
let turnWait = 0;

function sendAction(action) {
  fetch("/action", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(action),
  });
}

const typing = ev => ev.target instanceof HTMLInputElement;

document.addEventListener("keydown", ev => {
  const key = ev.key.toLowerCase();
  if (typing(ev) || !(key in KEY_ACTIONS)) return;
  ev.preventDefault();
  if (!held.includes(key)) held.push(key);
});

document.addEventListener("keyup", ev => {
  const i = held.indexOf(ev.key.toLowerCase());
  if (i >= 0) held.splice(i, 1);
});

window.addEventListener("blur", () => { held.length = 0; });

setInterval(() => {
  if (document.body.classList.contains("nowalk")) return;
  if (turnWait > 0) turnWait--;
  if (held.length === 0) return;

  const action = KEY_ACTIONS[held[held.length - 1]];
  if (action.type === "turn") {
    if (turnWait > 0) return;
    turnWait = 1;
  }
  sendAction(action);
}, MOVE_TICK_MS);