const menuList = document.getElementById("menu-list");
const cascade = document.getElementById("cascade");

let openView = null;

function buildMenu() {
  for (const cmd of COMMANDS) {
    const button = document.createElement("button");
    button.textContent = cmd.name;
    button.addEventListener("click", () => onCommand(cmd));
    menuList.appendChild(button);
  }
}

function choicesFor(source) {
  if (!lastState) return [];
  switch (source) {
    case "roomItems": return lastState.room.items;
    case "inventory": return lastState.inventory;
    case "npcs":      return lastState.room.npcs;
    case "players":   return lastState.room.players.filter(p => p !== lastState.self);
    case "invites":   return lastState.invites;
    case "exits":     return Object.keys(lastState.room.exits).sort();
    default:          return [];
  }
}

function closeCascade() {
  openView = null;
  renderCascade();
}

function addChoice(label, dimLabel, onClick) {
  const button = document.createElement("button");
  button.append(label);
  if (dimLabel) {
    const dim = document.createElement("span");
    dim.className = "dim";
    dim.textContent = " " + dimLabel;
    button.appendChild(dim);
  }
  button.addEventListener("click", onClick);
  cascade.appendChild(button);
}

function renderCascade() {
  cascade.replaceChildren();
  if (!openView) return;

  const title = document.createElement("div");
  title.className = "cascade-title";
  title.textContent = openView.title;
  cascade.appendChild(title);

  if (openView.yesNo) {
    addChoice("Yes", "", () => {
      sendCommand("MOVE", [openView.exit]);
      closeCascade();
    });
    addChoice("No", "", closeCascade);
    return;
  }
  
  if (openView.subs) {
    for (const sub of openView.subs) {
      addChoice(sub.name, "", () => onSub(sub));
    }
    return;
  }

  const choices = choicesFor(openView.source);
  if (choices.length === 0) {
    const empty = document.createElement("div");
    empty.className = "dim";
    empty.textContent = "(nothing)";
    cascade.appendChild(empty);
    return;
  }
  for (const id of choices) {
    const plain = ["players", "invites", "exits"].includes(openView.source);
    const label = plain ? id : shortName(id);
    const full = openView.source === "exits" ? lastState.room.exits[id] : (label === id ? "" : id);
    addChoice(label, full, () => {
      sendCommand(openView.name, [...openView.prefix, id]);
      closeCascade();
    });
  }
}

function toggle(view) {
  openView = openView && openView.title === view.title ? null : view;
  renderCascade();
}

function onSub(sub) {
  const parent = openView.name;
  if (sub.source) {
    openView = { title: `${parent} ${sub.name}`, name: parent, prefix: [sub.name], source: sub.source };
    renderCascade();
    return;
  }
  sendCommand(parent, [sub.name]);
  closeCascade();
}

function onCommand(cmd) {
  if (cmd.local) { interact(); return; }
  if (cmd.sub) {
    toggle({ title: cmd.name, name: cmd.name, subs: cmd.sub });
  } else if (cmd.source) {
    toggle({ title: cmd.name, name: cmd.name, prefix: [], source: cmd.source });
  } else {
    closeCascade();
    sendCommand(cmd.name, []);
  }
}


function interact() {
  closeCascade();
  fetch("/interact", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: "{}",
  });
}

function showConfirm(c) {
  openView = { title: c.title, name: "MOVE", yesNo: true, exit: c.exit };
  renderCascade();
}

document.addEventListener("keydown", ev => {
  if (ev.key === "Escape") closeCascade();
});

buildMenu();