function el(tag, cls, text) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text !== undefined) e.textContent = text;
  return e;
}

function healthBar(hp, maxHp, width) {
  if (maxHp <= 0) return "░".repeat(width);
  hp = Math.min(Math.max(hp, 0), maxHp);
  let filled = Math.floor(hp * width / maxHp);
  if (hp > 0 && filled === 0) filled = 1;
  return "█".repeat(filled) + "░".repeat(width - filled);
}

function actButton(label, cmd, args) {
  const b = el("button", "act", label);
  b.addEventListener("click", () => sendCommand(cmd, args));
  return b;
}

function section(title, count) {
  return el("div", "info-title", count === undefined ? title : `${title} (${count})`);
}

function empty() {
  return el("div", "dim", "-");
}

function entityRow(id, actions) {
  const row = el("div", "row");
  row.append(el("span", "", shortName(id)), el("span", "dim", id));
  for (const [label, cmd] of actions) row.append(actButton(label, cmd, [id]));
  return row;
}

function entityList(ids, actions) {
  return ids.length ? ids.map(id => entityRow(id, actions)) : [empty()];
}

function roomColumn(s) {
  const col = el("div", "info-col");
  col.append(el("div", "info-title", s.room.name || "-"));
  if (s.room.description) col.append(el("div", "dim", s.room.description));

  col.append(section("Exits"));
  const exits = Object.keys(s.room.exits).sort();
  if (exits.length === 0) col.append(empty());
  for (const dir of exits) {
    const row = el("div", "row");
    row.append(actButton(dir, "MOVE", [dir]), el("span", "dim", s.room.exits[dir]));
    col.append(row);
  }

  col.append(section("Players", s.room.players.length));
  col.append(el("div", "", s.room.players.join(", ") || "-"));

  col.append(section("NPCs", s.room.npcs.length));
  col.append(...entityList(s.room.npcs, [["Talk", "TALK"], ["Attack", "ATTACK"]]));

  col.append(section("Items", s.room.items.length));
  col.append(...entityList(s.room.items, [["Take", "TAKE"]]));
  return col;
}

function youColumn(s) {
  const col = el("div", "info-col");
  col.append(el("div", "", `HP ${healthBar(s.hp, s.maxHp, 12)} ${s.hp}/${s.maxHp} | ${s.condition}`));
  col.append(el("div", "", `Room: ${s.room.players.length}   Server: ${s.online}`));

  if (s.group) {
    col.append(section("Group"));
    col.append(el("div", "", ["you", ...s.members].join(", ")));
  }
  if (s.invites.length) {
    col.append(section("Invited by"));
    for (const name of s.invites) {
      const row = el("div", "row");
      row.append(el("span", "", name), actButton("Join", "GROUP", ["JOIN", name]));
      col.append(row);
    }
  }

  col.append(section("Inventory", s.inventory.length));
  col.append(...entityList(s.inventory, [["Drop", "DROP"], ["Use", "USE"]]));
  return col;
}

function renderInfo(s) {
  applyLayout(s.noWalk)
  document.getElementById("info-body").replaceChildren(roomColumn(s), youColumn(s));
}

function applyLayout(noWalk) {
  document.body.classList.toggle("nowalk", noWalk);
  const where = document.getElementById(noWalk ? "top" : "bottom");
  const menu = document.getElementById("menu");
  if (menu.parentElement !== where) where.prepend(menu);
}