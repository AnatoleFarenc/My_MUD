const dialogue = document.getElementById("dialogue");
const dialogueClose = document.getElementById("dialogue-close");

function closeDialogue() {
  dialogue.hidden = true;
}

es.addEventListener("dialogue", e => {
  const d = JSON.parse(e.data);
  document.getElementById("dialogue-npc").textContent = d.NPC;
  document.getElementById("dialogue-text").textContent = d.Text;
  dialogue.hidden = false;
  dialogueClose.focus();
});

dialogueClose.addEventListener("click", closeDialogue);
document.addEventListener("keydown", e => {
  if (e.key === "Escape" && !dialogue.hidden) closeDialogue();
});

let over = false;

es.addEventListener("ended", () => {
  over = true;
  es.close();
  document.getElementById("dialogue-npc").textContent = "Disconnected";
  document.getElementById("dialogue-text").textContent =
    "The connection is closed. Restart the client to play again.";
  dialogueClose.hidden = true;
  dialogue.hidden = false;
});

function closeDialogue() {
  if (!over) dialogue.hidden = true;
}