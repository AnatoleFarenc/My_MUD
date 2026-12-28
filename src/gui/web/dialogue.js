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