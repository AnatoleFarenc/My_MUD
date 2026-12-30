*This project has been created as part of the 42 curriculum by <anfarenc>, <dgarrido>[, <shapetit>].*

# TAP — The Answer Protocol

> A shared-world retro multiplayer text adventure (MUD) built with a TCP server, a CLI client, and a GUI client following RFC 42TAP.

---

## Description

<!-- Provide a clear overview of the project, its goals, and its key features. -->

**TAP (The Answer Protocol)** is a multiplayer text adventure inspired by classic Multi-User Dungeons (MUDs). This type of game was created before games were fun. So we took some liberties to make it more fun and interactive, the way a video game should be. The command-line-only terminal with no visuals? All of that went straight to the trash bin... or even the garbage collector.

With this goal in mind, we built a terminal interface controlled with just a few keystrokes, where every input sends commands to the server—complete with raycasting... We basically "Doomified" a MUD a little bit, because DOOM never disappoints except the Marvel one (kisses to Avengers: Doomsday). We also changed one big rule of traditional MUDs: we gave the player the freedom to walk around inside rooms, so no more room-to-room movement.

For the overall art direction, we aimed for something leaning more toward dark fantasy—all of our inspirations are in design/inspi.svg. Once again, we drew from something that never disappoints: Berserk (okay, maybe not Berserk 2016 leave it alone, it has suffered enough), and we decided to explore the stages of grief. We created everything with this theme in mind, with bosses, items, and quests all based on it. You can find all the details in design/grayout_game_design_document.md.

### Key Features

- **TCP Server**: 
- **CLI Client**: 
- **GUI Client**: 
- **Static World Data**: 

### Tech Stack

- **Language**: `<Go>`
- **Build System**: `<Makefile / Go modules>`
- **GUI Toolkit**: `<Web>`
- **World Data Format**: `<YAML / JSON>`

---

## Instructions

<!-- Relevant information about prerequisites, installation, and quick start. -->

### Prerequisites

- `<Compiler / Toolchain and minimum version>`
- `<GUI library dependencies>`
- `<Build tool / linter>`

### Installation

```bash

```

---

## Building and Running

<!-- Detailed instructions for your chosen build tool and how to run each component. -->

### Available Build Targets / Commands

| Target / Command | Description |
| :--- | :--- |
| `<install-deps>` | Install project dependencies |
| `<build>` | Compile server, CLI client, and GUI client |
| `<run-server>` | Start the TAP TCP server |
| `<run-client>` | Launch the CLI client |
| `<run-client-gui>` | Launch the GUI client |
| `<lint>` | Run the language linter / formatter checks |
| `<clean>` | Remove build artifacts |

### Running the Server

```bash
<command-to-run-server> --host <host> --port <port> --world <path/to/world.yaml>
```

### Running the CLI Client

```bash
<command-to-run-cli-client> --host <host> --port <port>
```

### Running the GUI Client

```bash
<command-to-run-gui-client> --host <host> --port <port>
```

---

## Architecture

<!-- Explain your server, CLI client, and GUI client design choices. -->

### Server Architecture

- **Command Dispatching**: 
- **Concurrency Model**: 
- **Disconnect Handling**: 
- **Dynamic Item Management**: `<For each drop item we create a id with the name of the item with a underscore between and we add the room and n number of item drop in the room before. When someone take an item we check his position and find the id of what the player search for and add it to his inventory>`

### CLI Client

- **Command Interface Choice**: 
- **Asynchronous Event Handling**: 

### GUI Client

- **Toolkit & Layout**: 
- **Real-Time Updates**: 
---

## Protocol Implementation

<!-- Document adherence to RFC 42TAP, supported commands/events, and any deviations with justification. -->

### Compliance Overview

- **Transport & Framing**: TCP sockets, UTF-8 encoding, `\n`-terminated line messages.
- **Supported Commands**: `CONNECT`, `LOOK`, `MOVE`, `CHAT`, `TAKE`, `DROP`, `INVENTORY`, `TALK`, `ATTACK`, `STATUS`, `QUEST`, `QUESTS`, `WHO`, `GROUP`, `QUIT`, `USE`, `WALK`
- **Error Handling**: `<Explain how malformed commands and protocol error codes are handled>`

### Deviations from RFC 42TAP

<!-- List and justify every deviation from RFC 42TAP, or explicitly state "None" if strictly compliant. -->

| Area | RFC 42TAP Specification | Our Implementation | Justification |
| :--- | :--- | :--- | :--- |
| `<e.g., Combat command>` | `<RFC behavior>` | `<Custom behavior>` | `<Why this choice was made>` |

---

## Combat System

<!-- Describe turn-based combat mechanics, damage formulas, initiative order, respawn, and additional commands. -->

### Core Mechanics

- **Player Health**: Players start with `100 HP`.
- **Enemy NPCs**: We had two type (bosses, ennemies) bosses drop important item for the main quest and the ennemie one give only some helpful one
- **Turn-Based Flow & Initiative Order**: The player is always first in combat and after the damage given to the monster we play the monster turn, and that end here waiting for another command attack.
- **Death & Respawn**: The player at death go back to the first room, he dont lose any item and he get his health back
- **Broadcasting & Logging**: `<Explain how combat results are broadcast to relevant players and logged>`

### Combat Commands

| Command | Description |
| :--- | :--- |
| `ATTACK <target>` | `<Describe behavior and counter-attack trigger>` |
| `STATUS` | `<Describe health and combat status output>` |

---

## Quest System

<!-- Explain quest progression mechanics, completion validation, and reward systems. -->

### Progression & Validation

- **State Machine**: `<Available -> Accepted -> In Progress -> Completed>`
- **Completion Validation**: `<The player is attended to talk to the npc who had given the quest to check if the condition are meet and made progression if he did>`
- **Reward System**: `<Describe rewards granted upon completion (items, HP restore, unlocks, etc.)>`

### Available Quests

| Quest ID | Name | Objective | Reward |
| :--- | :--- | :--- | :--- |
| `<quest_1>` | `<The Path Of Grief>` | `<Bring the Heads of Wrath, the Hands of the Bargaining, and the Heart of Sorrows to the Presence of the Lake.>` | `<npc.her>` |
| `<quest_2>` | `<promise without value>` | `<Bring a promise to The bargainer.>` | `<item.hands_of_bargaining>` |

---

## World Design

<!-- Describe your world layout, room connections (min 8 rooms with loops + optional branch), NPC roles (min 3), and item distribution (min 4 items, min 2 obtainable). -->

### World Map & Room Connections

Check the folder map at the root of the repo

### NPCs

<!-- At least 3 distinct NPC roles (e.g., dialogue, quest-giver, enemy). -->

| NPC | Role | Location | Description |
| :--- | :--- | :--- | :--- |
| `<npc_1>` | `<Dialogue>` | `<Room>` | `<Short description>` |
| `<lake_presence>` | `<Quest-Giver>` | `<loc.start>` | `<A faint reflect of the surface of the lake>` |
| `<The Bargainer>` | `<Quest-Giver>` | `<loc.jail>` | `<A pale old man that had given everything he had>` |
| `<The Lost One>` | `<Enemy>` | `<loc.alley1>`  `<loc.alley2>` | `<A wandering husk whispering fragments of forgotten anger>` |
| `<The Blind Rage>` | `<Enemy>` | `<loc.wrath_room>` | `<A wandering husk whispering fragments of forgotten anger>` |
| `<ache_of_sadness>` | `<Enemy>` | `<loc.sorrow_room>` | `<A motionless figure sitting in ankle-deep blue water, weeping endlessly>` |
| `<Her>` | `<Dialogue>` | `<loc.start>` | `<An amalgam of sorrow, wrath, and broken bargains rising from the lake>` |

### Items

<!-- At least 4 distinct items, with at least 2 obtainable in-world. -->

| Item ID | Display Name | Obtainable | Initial Location | Description |
| :--- | :--- | :--- | :--- | :--- |
| `<item_1>` | `<health_potion>` | `Yes` | `<A dim vial that restores 30 HP>` |
| `<item_2>` | `<White Chrysanthemums>` | `Yes` | `<A fine ornemented sword who the reflection is just unbearable>` |
| `<item_3>` | `<Red Chrysanthemums>` | `Yes` | `<A fine ornemented sword with a bloody blade>` |
| `<item_4>` | `<Promise>` | `Yes` | `<A fragile, unspoken vow—weightless yet valuable to the right hands>` |
| `<item_5>` | `<Heads of Wrath>` | `Yes` | `<A remnant torn from The Blind Rage, pulsing with crimson heat>` |
| `<item_6>` | `<Hands of the Bargaining>` | `Yes` | `<Pale, outstretched hands traded away by The Bargainer>` |
| `<item_7>` | `<Heart of Sorrows>` | `Yes` | `<A cold, tear-soaked heart left behind by the Ache of Sadness>` |
| `<item_8>` | `<Memory>` | `Yes` | `<A warm fragment of what once was—and the strength to move forward>` |

---

## Server Logging

<!-- Document logging format, log levels, event types, output destinations, monitoring, and abuse detection. -->

### Log Format & Levels

- **Format**: `<e.g., Structured JSON with ISO-8601 timestamps>`
- **Log Levels**: `INFO`, `WARN`, `ERROR`
- **Output Destinations**: `<e.g., stdout / stderr / log file>`

```json
{
  "timestamp": "2026-01-01T12:00:00.000Z",
  "level": "INFO",
  "event": "CLIENT_CONNECT",
  "ip": "127.0.0.1",
  "player": "alice"
}
```

### Logged Event Types

- Client connections and disconnections (with timestamps and IP addresses)
- Incoming commands (with player name and parameters)
- Server responses and protocol error codes
- World state changes (item movements, NPC interactions, combat results)
- Quest progress and completion events

### Monitoring & Abuse Detection

- **Abuse Patterns Detected**: `<Explain detection and logging of command flooding, rapid connections, etc.>`
- **Performance Impact**: `<Explain how logging avoids impacting server responsiveness>`

---

## Testing

<!-- Explain how to test multiplayer functionality, combat system, and quest mechanics. -->

### Automated Tests

```bash
<command-to-run-tests>
```

### Manual & Multiplayer Testing

1. **Multiplayer & Presence**: `<Steps to connect multiple CLI/GUI clients, move between rooms, chat, and verify real-time events and disconnect cleanup>`
2. **Dynamic Items**: `<Steps to test TAKE/DROP with IDs and multi-word names across multiple players without duplication>`
3. **Combat System**: `<Steps to test ATTACK, counter-attacks, STATUS, additional combat commands, and 0 HP respawn>`
4. **Quest Mechanics**: `<Steps to accept, progress, validate, and complete quests>`
5. **Cross-Client Interoperability**: `<Steps to verify CLI/GUI clients work with another group's RFC 42TAP server>`

---

## Group Contributions

<!-- Clearly indicate each team member's responsibilities and contributions. -->

| Member | Login | Responsibilities & Contributions |
| :--- | :--- | :--- |
| `<Anatole>` | `<anfarenc>` | `<CLI client, GUI client>` |
| `<David>` | `<dgarrido>` | `<Server>` |
| `<Shawn>` | `<shapetit>` | `<world design, combat & quest systems>` |

---

## Resources

<!-- List classic references (documentation, articles, tutorials) and describe how AI was used. -->

### References

- RFC 42TAP Specification (provided with the project)
- `<Language / Networking documentation>`
- `<GUI toolkit documentation>`
- `<Articles / tutorials used>`

### AI Usage

<!-- Specify clearly for which tasks and which parts of the project AI tools were used. -->

- **Documentation**: `<e.g., Structuring the README template based on subject requirements>`
- **Design / Debugging / Code**: `<Specify exact tasks, components, and how outputs were reviewed and tested with peers>`
