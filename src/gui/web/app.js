const es = new EventSource("/events");

const shortName = id => id.split(".").pop();

const MAX_LINES = 500;
const SCOPES = new Set(["ROOM", "GLOBAL", "GROUP"]);

const CHANNELS = ["GLOBAL", "ROOM", "GROUP"];
let channel = "GLOBAL";
const channelButton = document.getElementById("channel");
const input = document.getElementById("cmd");

const FRAME_COLS = 160;
const FRAME_ROWS = 34;
const sceneImg = document.getElementById("scene");
let frameCount = 0;

function addLine(panelId, text, cls) {
  const panel = document.getElementById(panelId);
  const atBottom = panel.scrollTop + panel.clientHeight >= panel.scrollHeight - 20;

  const line = document.createElement("div");
  line.textContent = text;
  if (cls) line.className = cls;
  panel.appendChild(line);

  if (panel.children.length > MAX_LINES + 1) panel.children[1].remove();
  if (atBottom) panel.scrollTop = panel.scrollHeight;
}

function sendCommand(name, args) {
  fetch("/command", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name, args }),
  });
}

let lastState = null;

es.addEventListener("state", e => {
  lastState = JSON.parse(e.data);
  renderInfo(lastState);
  renderInfo(lastState);
  refreshView();
  renderCascade();
  if (channel === "GROUP" && !lastState.group) {
    channel = "GLOBAL";
    showChannel();
  }
});

es.addEventListener("log", e => {
  const l = JSON.parse(e.data);
  addLine("logp", l.text, l.error ? "error" : "");
});

es.addEventListener("chat", e => {
  const c = JSON.parse(e.data);
  const cls = SCOPES.has(c.scope) ? "scope-" + c.scope.toLowerCase() : "";
  addLine("chat", `[${c.scope}] ${c.from}: ${c.text}`, cls);
});

es.addEventListener("ended", e => {
  over = true;
  es.close();
  const lost = JSON.parse(e.data) !== "bye";
  document.getElementById("dialogue-npc").textContent =
    lost ? "Server disconnected" : "Disconnected";
  document.getElementById("dialogue-text").textContent = lost
    ? "The connection to the server was lost. Restart the client to reconnect."
    : "You left the game. Restart the client to play again.";
  dialogueClose.hidden = true;
  dialogue.hidden = false;
});

es.addEventListener("view", refreshView);

es.addEventListener("confirm", e => showConfirm(JSON.parse(e.data)));

function showChannel() {
  channelButton.textContent = channel;
}

function nextChannel() {
  const inGroup = lastState && lastState.group;
  do {
    channel = CHANNELS[(CHANNELS.indexOf(channel) + 1) % CHANNELS.length];
  } while (channel === "GROUP" && !inGroup);
  showChannel();
}
channelButton.addEventListener("click", nextChannel);

document.getElementById("f").addEventListener("submit", ev => {
  ev.preventDefault();
  const text = input.value.trim();
  input.value = "";
  if (!text) return;

  if (text.startsWith("/")) {
    const [name, ...args] = text.slice(1).split(/\s+/);
    sendCommand(name, args);
  } else {
    sendCommand("CHAT", [channel, text]);
  }
});

document.addEventListener("keydown", ev => {
  if (ev.key === "Enter" && document.activeElement === document.body) {
    ev.preventDefault();
    input.focus();
  }
});

function refreshView() {
  if (document.body.classList.contains("nowalk")) return;
  sceneImg.src = `/frame.png?cols=${FRAME_COLS}&rows=${FRAME_ROWS}&n=${++frameCount}`;
}

sceneImg.addEventListener("error", () => { sceneImg.hidden = true; });