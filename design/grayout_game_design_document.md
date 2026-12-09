# Game Design Document

* **Name:** Grayout
* **Gameplay Loop:** Search for items to bring back to the lobby.
* **World Design:** Progress through the different stages of grief, which require you to collect body parts requested at the lobby by a lake or a puddle. Once assembled, these body parts form a monster to defeat. Upon death, it drops a single item (**Memory**), representing the acceptance and reconstruction stages of grief.

---

## Stages of Grief

### 1. Shock
* **Concept:** Represented simply by the start of the game with the `<Connect>` (or `<Log in>`) button and its color.
* **Color:** `<Bright Yellow>` (color of the button).

### 2. Denial
* **Concept:** Speak to the lake to retrieve the sword, featuring dialogue choices that imply the character is in denial.
* **Color:** `<Grey>` (represented by the entirety of the game).
* **Dialogue:** `<>`

### 3. Anger
* **Concept:** Connects back to denial by preventing the player from using the sword because of its reflection. The solution is to use the sword on oneself to coat it in blood, then clear a few rooms of monsters—including the boss representing anger, who drops a body part.
* **Color:** `<Red>`
* **Body Part:** `<Heads of Wrath>`

### 4. Bargaining
* **Concept:** Represented by an NPC who offers a quest involving a trade in order to obtain a body part.
* **Color:** `<Yellow>` (symbolizing the hope of a compromise between the red of anger and the blue of depression).
* **Body Part:** `<Hands of the Bargainer>`

### 5. Sadness (Depression)
* **Concept:** A boss is located in a room filled with ankle-deep water. It sits in the center of the room crying, where only the tears [are visible/interactable]. *(Note: The original French sentence was slightly cut off at "ou seul les larme").*
* **Color:** `<Blue>` (tears).
* **Body Part:** `<Heart of Sorrows>`

### 6. Acceptance
* **Concept:** Bring the body parts back to the lake, which will change color.
* **Color:** `<Green>`
* **Dialogue:** `<I know she's gone and she's not coming back… I just need to see her one last time.>`

### 7. Reconstruction
* **Concept:** The monster spawns after the previous quest is completed.
* **Color:** `<Blue, Green, Yellow, Red>`

---

## Items
* `[1]` "White Chrysanthemums"
* `[2]` "Red Chrysanthemums"
* `[3]` "Heart of Sorrows"
* `[4]` "Heads of Wrath"
* `[5]` "Hands of the Bargaining" *(Note: Listed as "Hands of the Bargainer" above)*
* `[6]` "Promise"

## NPCs
* `[1]` **"Presence of the Lake"**: NPC at the lake who gives you the sword and the main quest.
* `[2]` **"Her"**: Final boss of the game.
* `[3]` **"The Bargainer"**: Gives you a trade quest to obtain the *Hands of the Bargaining*.
* `[4]` **"Ache of Sadness"**: Boss that drops the *Heart of Sorrows*.
* `[5]` **"The Blind Rage"**: Boss that drops the *Heads of Wrath*.
* `[6]` **"The Lost One"**: Minion of *The Blind Rage* that can give you [item/info]. *(Note: Cut off in original text)*.

## Quests
* `[1]` **"The Path Of Grief"** *(Given by the Presence of the Lake)*
  * **Objective:** Give the *Heart of Sorrows*, *Heads of Wrath*, and *Hands of the Bargaining* to the lake.
* `[2]` **"A Promise Without Value"** *(Given by The Bargainer)*
  * **Objective:** Give him a *Promise*.