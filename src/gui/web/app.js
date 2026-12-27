const log = document.getElementById("log");
const add = (t) => { log.textContent += t + "\n"; };

const es = new EventSource("/events");

const shortName = id => id.split(".").pop();
const names = list => list.length ? list.map(shortName).join(", ") : "-";

function healthBar(hp, maxHp, width) {
  if (maxHp <= 0) return "░".repeat(width);
  hp = Math.min(Math.max(hp, 0), maxHp);
  let filled = Math.floor(hp * width / maxHp);
  if (hp > 0 && filled === 0) filled = 1;
  return "█".repeat(filled) + "░".repeat(width - filled);
}

function renderInfo(s) {
  const lines = [
    `HP ${healthBar(s.hp, s.maxHp, 12)} ${s.hp}/${s.maxHp} | ${s.condition}`,
    `${s.online} online`,
    s.room.name,
    `Exits: ${Object.keys(s.room.exits).join(", ") || "-"}`,
    `Players: ${s.room.players.join(", ") || "-"}`,
    `Items: ${names(s.room.items)}`,
    `NPCs: ${names(s.room.npcs)}`,
  ];
  if (s.group){
    const who = ["you", ...s.members]
    lines.push(`GROUP: ${who.join(", ")}`)  
    };
  if (s.invites.length) lines.push(`Invited by: ${s.invites.join(", ")}`);
  document.getElementById("info-body").textContent = lines.join("\n");
}

es.addEventListener("state", e => renderInfo(JSON.parse(e.data)));
es.addEventListener("log", e => {
  const l = JSON.parse(e.data);
  add((l.error ? "! " : "") + l.text);
});
es.addEventListener("chat", e => {
  const c = JSON.parse(e.data);
  add("[" + c.scope + "] " + c.from + ": " + c.text);
});
es.addEventListener("ended", e => add("-- " + e.data));

document.getElementById("f").addEventListener("submit", ev => {
  ev.preventDefault();
  const [name, ...args] = document.getElementById("cmd").value.trim().split(/\s+/);
  fetch("/command", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name, args }),
  });
  document.getElementById("cmd").value = "";
});