## Event Graph

```mermaid
graph LR
    EVT --> ROOM
    EVT --> GLOBAL
    EVT --> GROUP
    EVT --> STATS

    ROOM --> R1[PRESENCE]
    R1 --> R1a["ENTER username"]
    R1 --> R1b["LEAVE username"]
    ROOM --> R2["CHAT username message"]

    GLOBAL --> G1["CHAT username message"]

    GROUP --> P1["INVITE leader"]
    GROUP --> P2["JOIN username"]
    GROUP --> P3["LEAVE username"]
    GROUP --> P4["CHAT username message"]

    STATS --> S1["players=count (no name)"]
```

# Architecture: 3D rendering client

This section describes how the client draws the world, what it sends to the
server and what it expects back. It is meant for the "Architecture" and
"Protocol Implementation" parts of the project README.

## Overview

The client is split into three layers. Each one only knows the layer below it.

| Package | Role |
|---|---|
| `world` | Pure game state: position, angle, other players, items, doors. No drawing, no network. |
| `view` | The `Scene`: turns the state into a picture with the `rendu` raycasting engine. |
| `cli` | Keyboard, menu, chat, and the link with the server. Built with Bubble Tea. |

The server is the authority (taking an item, changing room). The client
**predicts** only its own walking: it moves immediately and the server
corrects the position if needed.

## Data flow

```
key ──► cli ──► world.State.Do ──► Request ──► Link ──► server

server ──► Link ──► Event ──► world.State.Apply ──► Version++
                                                      │
                                       terminal ◄── view.Scene.Frame
```

- `Do` is the player's intent (and local prediction). It returns the requests to send.
- `Apply` is a fact told by the server. It only changes the state.
- `Version` increases on every real change. `Scene.Frame` redraws only when
  `Version` or the window size changed, otherwise it returns the cached picture.

The CLI talks to the network through one small interface, so the real TCP link
and a fake in-process server (used in tests) are interchangeable:

```go
type Link interface {
    Send(world.Request)
    Events() <-chan world.Event
}
```

## What the client sends

| Player action | Line sent |
|---|---|
| Walk (`w` `a` `s` `d`, arrows) | `WALK <x> <y>` (new position, 2 decimals) |
| Turn (`q` / `e`) | nothing: the angle is local |
| Interact (`f`) next to an item | `TAKE <id>` |
| Interact (`f`) next to a door, then confirm | `MOVE <exit>` |
| Menu and chat | standard RFC commands |

## What the client receives

| Event | Effect on the state |
|---|---|
| `SelfMoved` | our position given by the server (spawn, correction) |
| `EntityMoved`, `EntityLeft` | another player appears, moves or leaves |
| `ItemSpawned`, `ItemGone` | an item appears or disappears |
| `DoorSpawned` | an exit of the current room |
| `Notice` | a text shown in the message area |

`SelfTurned` exists only on the client: it gives the starting angle. The
server never knows where the player looks.

## What is drawn, and where the data comes from

| Element | Source |
|---|---|
| Walls, floor, ceiling, textures, start camera | the JSON config and the `.txt` map of the room |
| Decor (table, pillar) | entities declared in the JSON config (local only, they block movement) |
| Other players, items, doors | the server, through events |
| Sprites | `player.png` (players), `key.png` (items, chosen by item type), `door.png` (doors) |

Sprite paths are relative to the config folder.

Server-driven entities are not in the JSON config. `Scene.sync` creates them in
the engine with `AddEntity` when the state changes (names: the player id,
`item:<id>`, `door:<id>`), updates their position, and removes the ones that
are no longer in the state. The scene remembers what it created, so it never
touches the decor declared in the JSON.

## Movement and collisions

- The player has a free **angle** (radians, 0 = east). `q` / `e` turn by 15 degrees,
  so the player can walk in any direction, including diagonals.
- A step is 0.25 cell. `w a s d` walk forward, left, back, right relative to the angle.
- A point is walkable if the four corners of the player (radius 0.25) are
  not in a wall and no blocking entity is there.
- When a wall is hit, the player slides along it instead of stopping.
- Players, items and doors have a radius of 0: **players do not block each other**.
  Only decor declared in the JSON config blocks movement.

## Doors

A door is an entity announced by the server (`DoorSpawned`: id, exit name,
position). The player walks up to it (within 1.0 cell), presses `f`, and the
client asks "Go through the `<exit>` door? (y/n)". On `y` it sends `MOVE <exit>`.
Exit names are free text (the RFC does not fix a list), so a world can use
`north` as well as `northeast`.

## Protocol extensions (deviations from the RFC)

These choices go beyond the RFC and must be documented in "Protocol Implementation":

- **`WALK <x> <y>`**: free movement inside a room. The RFC only has `MOVE`
  between rooms. `MOVE <exit>` keeps its RFC meaning and works from anywhere in
  the room, so a client without `WALK` still plays.
- **Entity events** (proposed, to be confirmed with the server): `EVT ROOM ITEM SPAWN <id> <type> <x> <y>`,
  `EVT ROOM NPC SPAWN <id> <type> <x> <y>`, `EVT ROOM DOOR <id> <exit> <x> <y>`,
  `EVT ROOM ITEM GONE <id>` and `EVT ROOM POS <name> <x> <y>`.
- **Coordinates**: `x` is the column and `y` the row of the room map; the
  centre of a cell is at `(column + 0.5, row + 0.5)`.
- **Rate limit**: the client sends at most 5 `WALK` per second; the server
  counts movement in a separate flood category and aggregates its logs.

  ### Extension: `WALK` (free movement inside a room)

RFC 42TAP has no command for moving inside a room, only `MOVE` (change room).
To let clients walk freely and see each other move, we add one command.

    WALK <x> <y>

- `x`, `y`: absolute position in room coordinates (x = column, y = row, a cell
  centre is `index + 0.5`), two decimals.
- **The server never answers `WALK` with `OK` or `ERR`.** Clients therefore never
  wait for a reply, and replies to other commands stay matched in order.
- The server validates the position (inside the room, not in a wall). If it
  refuses it, it sends a correction: `EVT ROOM POS <user> <x> <y>`.
- Other clients learn about movement through the same `EVT ROOM POS` event.
- `MOVE` (room change) stays RFC-compliant and works from anywhere in the room.
  Clients trigger it by interacting with a door entity, after a confirmation.

#### Client-side rate limit (coalescing)

The CLI sends at most **5 `WALK` per second** (`walkEvery = 200ms`).
Between two sends, only the newest position is kept: positions are absolute, so
older ones are useless. The last position of a movement is always sent, so the
server never keeps a stale one. A pending `WALK` is discarded when a `MOVE`
is sent, so it cannot reach the new room.

Implementation: `netlink.NetLink` holds the latest line (`walk`) and a flag
(`walkDirty`), both guarded by a mutex. `Send` overwrites them, and the single
writer goroutine takes them on a 200 ms ticker.

The server should treat `WALK` as its own flood category and drop the excess
silently (no `ERR 429`, since `WALK` never gets a reply).