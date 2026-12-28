*This project has been created as part of the 42 curriculum by anfarenc, shapetit, <login-david>.*

# TAP — The Answer Protocol

A shared-world retro text adventure (MUD) written in Go: one TCP server that
speaks **RFC 42TAP**, a **terminal client** with a real-time 3D view, and a
**graphical client** that runs in the browser.

- [Description](#description)
- [Instructions](#instructions)
- [Resources](#resources)
- [Architecture](#architecture)
- [Protocol Implementation](#protocol-implementation)
- [Group Contributions](#group-contributions)
- [Building and Running](#building-and-running)
- [Testing](#testing)

---

## Description

TAP is a multiplayer text adventure. Players connect to a server, walk through
a world of rooms, pick up and drop items, talk to non-player characters (NPCs),
fight monsters, follow quests, chat with each other and form groups.

The goal of the project is to build the whole stack around a written protocol
(RFC 42TAP): the server, and two clients that any server of any group can be
used with, because they only rely on the RFC.

What is in the repository:

| Program | What it is |
|---|---|
| **Server** | TCP server: sessions, rooms, items, NPCs, combat, quests, groups, chat, logging. World data is loaded from YAML files. |
| **CLI client** | Terminal client built with Bubble Tea: 3D view of the room, cascading command menu, chat, journal, status panel. |
| **GUI client** | Graphical client: a small local Go program that serves a web page (rooms, inventory, buttons, chat, 3D view). |
| **Fake server** | A scripted server for testing the clients by hand, without the real server (`tools/fakeserver`). |

Main features:

- All 15 RFC commands (`CONNECT LOOK MOVE CHAT WHO GROUP TAKE DROP INVENTORY TALK ATTACK STATUS QUEST QUESTS QUIT`) and the events the server pushes (`EVT ROOM ...`, `EVT GLOBAL ...`, `EVT GROUP ...`, `EVT STATS ...`).
- Items are unique instances, referenced by id **or** display name, multi-word names included.
- A first-person **3D view** of the room drawn in the terminal (and in the browser) by our raycasting engine, with free walking, other players, items and doors as sprites.
- Both clients keep working on a server that does not know our one extension (`WALK`): they detect it and fall back to menu-only play.

---

## Instructions

**Requirements**

- Go (the version of `go.mod`).
- `make`.
- A terminal of at least 96×24 characters with true color (24-bit) for the CLI.
- A recent web browser for the GUI.

**Quick start** (three terminals, from the root of the repository):

```bash
make install            # download the Go modules
make run-server         # terminal 1: the server on 127.0.0.1:4242
make run-client         # terminal 2: the CLI client
make run-client-gui     # terminal 3: the GUI client, then open http://127.0.0.1:8080
```

Choose another name or address with variables:

```bash
make run-client NAME=bob ADDR=127.0.0.1:4242
make run-client-gui NAME=carol LISTEN=127.0.0.1:8081
```

Two players cannot have the same name: the server answers `ERR 201 NAME_IN_USE`.

The clients must be started **from the root of the repository**: the 3D
scene is read from `assets/view/config/config_donjon.json` with a relative path.

Details for each program are in [Building and Running](#building-and-running).

---

## Resources

**References**

- RFC 42TAP, the protocol document given with the subject.
- [The Go documentation](https://go.dev/doc/) and the standard library: `net`, `bufio`, `log/slog`, `sync`, `net/http`, `embed`, `image/png`, `testing`, `httptest`.
- [Effective Go](https://go.dev/doc/effective_go) and the [Go memory model](https://go.dev/ref/mem), for the concurrency design (goroutines, channels, mutexes, the race detector).
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss): terminal UI (Elm-style model / update / view).
- [Server-Sent Events](https://html.spec.whatwg.org/multipage/server-sent-events.html) (HTML Living Standard), used between the GUI program and the browser.
- [Raycasting tutorials](https://lodev.org/cgtutor/raycasting.html) (Lode Vandevenne), behind our 3D engine.
- Our own rendering engine, [`3d-Term-View`](https://github.com/AnatoleFarenc/3d-Term-View), imported as the `rendu` package.
- [ANSI escape codes](https://en.wikipedia.org/wiki/ANSI_escape_code): the engine draws with half-block characters in 24-bit color.
- OWASP notes on localhost web services (Origin check, content-type check, no `innerHTML`), applied to the GUI bridge.

**How AI was used**

We used an AI assistant (Claude, by Anthropic) as a tutor and pair-programming partner, and always as a helper, not as an author we do not understand.

- *Client side (anfarenc).* The assistant explained a concept first, then gave code in small pieces. The author typed it, ran it, read the errors and sent them back for correction. Subjects covered: the layering of `world` / `view` / `netlink` / `cli` / `gui`, concurrency in the network layer, the Bubble Tea model, the GUI bridge, unit tests, the fake server, the `WALK` detection.
- *Reviews and explanations.* Line-by-line explanations of code the author wanted to master (for example the Server-Sent Events handler, the movement request flow), and review of edge cases (lock ordering, reply matching).
- *Documentation.* A draft of this README was written with the assistant from the code and data of the repository, then checked and corrected by the team.
- *Not delegated.* Design decisions (protocol extensions, what the clients show), tests on the real servers, and the final reading of everything that is submitted.

Every part generated with AI was read, tested, and can be explained by the member who submits it.

---

## Architecture

### Overview

```mermaid
flowchart LR
    subgraph clients["Clients"]
        CLI["CLI client<br/>(Bubble Tea)"]
        BR["Browser<br/>(HTML / JS)"]
        GUI["GUI program<br/>(Go, local web server)"]
        BR <-->|"HTTP + SSE<br/>localhost only"| GUI
    end
    NL["netlink<br/>(TCP link, reply matching)"]
    SRV["TAP server<br/>(TCP, RFC 42TAP)"]
    DATA[("World data<br/>YAML")]
    CLI --> NL
    GUI --> NL
    NL <-->|"one line per message<br/>UTF-8, TCP"| SRV
    SRV --- DATA
```

Both clients share the same Go packages for everything that is not display:
the protocol table, the network link and the game state. Only the last layer
(terminal or web page) is different.

### Client design

The clients are split in layers. Each layer only knows the one below it.

```mermaid
flowchart TB
    subgraph ui["User interface"]
        CLI["cli<br/>keyboard, menu, chat, panels"]
        GUI["gui<br/>web page, HTTP + SSE bridge"]
    end
    VIEW["view<br/>Scene: state to picture (rendu engine)"]
    WORLD["world<br/>State, events, actions"]
    NL["netlink<br/>TCP link, reply matching, translation"]
    PROTO["protocol<br/>message parser, command table"]
    CLI --> VIEW
    GUI --> VIEW
    CLI --> WORLD
    GUI --> WORLD
    VIEW --> WORLD
    CLI --> NL
    GUI --> NL
    NL --> WORLD
    NL --> PROTO
    CLI --> PROTO
```

| Package | Role |
|---|---|
| `protocol` | Parses server lines (`OK`, `ERR`, `EVT`). Holds the **command table** (`protocol.Commands`): every command, its arguments, and where their possible values come from (exits, NPCs, players, items, inventory, invitations). The menus, the forms and the checks are all generated from this single table. |
| `netlink` | The TCP link. Handshake, one writer and one reader goroutine, matching of each reply to the command that asked for it, translation of server lines into game events. |
| `world` | Pure game state: position, angle, room, inventory, health, group. No drawing, no network. |
| `view` | The `Scene`: turns the state into a picture with the `rendu` raycasting engine. |
| `cli` | Terminal client (Bubble Tea). |
| `gui` | Bridge between the browser and the link, plus the embedded web page. |
| `sim` | A local in-process simulator (CLI started without `-addr`). |

### Data flow

```mermaid
flowchart LR
    K["key / button"] --> DO["State.Do<br/>(intent + local prediction)"]
    DO --> REQ["Request"]
    REQ --> LINK["Link.Send"]
    LINK --> S["server"]
    S --> EV["Link.Events<br/>(Event)"]
    EV --> AP["State.Apply<br/>(fact told by the server)"]
    AP --> VER["Version++"]
    VER --> DRAW["Scene.Frame<br/>(redraw only if Version changed)"]
```

- `Do` is the player's **intent**. It returns the requests to send.
- `Apply` is a **fact told by the server**. It only changes the state.
- The server is the authority (taking an item, changing room). The client
  predicts **only its own walking**; the server corrects it if needed.

Both clients talk to the network through the same small interface, so the TCP
link, the local simulator and the fake in-process links used in the tests are
interchangeable:

```go
type Link interface {
    Send(world.Request)
    Events() <-chan world.Event
    Close() error
}
```

### Network layer: matching replies to commands

TAP replies (`OK` / `ERR`) carry no command name. The link therefore keeps a
first-in-first-out list of the commands it has sent, and gives each reply to
the oldest one. Consequences:

- A command that gets no reply must never be in the list: `WALK` is the only one.
- Background refreshes (health during a fight, inventory after `USE`) are *silent* requests: their reply updates the state but writes nothing in the journal.
- Server lines that cannot be understood are shown as they came, never dropped.

### The 3D view

```mermaid
flowchart LR
    JSON["config JSON<br/>(textures, decor, start)"] --> SC["view.Scene"]
    MAP["room map<br/>(.txt)"] --> SC
    ST["world.State<br/>(players, items, doors)"] --> SC
    SC --> ENG["rendu engine<br/>(raycasting)"]
    ENG --> ANSI["ANSI frame<br/>half blocks, 24-bit color"]
    ANSI --> T["terminal (CLI)"]
    ANSI --> PNG["PNG (GUI, /frame.png)"]
```

| Element | Source |
|---|---|
| Walls, floor, ceiling, textures, start camera | the JSON config and the `.txt` map of the room |
| Decor (table, pillar) | entities declared in the JSON config (local only, they block movement) |
| Other players, items, NPCs | the server, through events |
| Doors | the digits `1`-`8` of the room map (the digit gives the exit: `1` north, `3` east, `5` south...) |
| Sprites | `door.png`, `player.png` and the table `assets/view/config/sprites.json` (see below) |

Server-driven entities are not in the JSON config: `Scene.sync` creates them in
the engine when the state changes, updates their position, and removes the ones
that are no longer in the state. The decor of the config is never touched.

**Sprites.** The server never sends a file name. It sends a type (`herbs`,
`baker`), and the client chooses the picture with `sprites.json`: first the full
id (`item.herbs`), then the id without its prefix, then the type, then
`default`. A missing file falls back to a built-in table, so a server with new
item types never breaks the view.

**Movement.** The player has a free angle (`q` / `e` turn by 15°), a step is
0.25 cell, and a point is walkable if the four corners of the player (radius
0.25) are not in a wall. On a wall the player slides along it. Players do not
block each other.

**Doors.** Doors are part of the room map, not of the network protocol: a digit
`1`-`8` in the `.txt` map is a gap in the wall (a cell without wall) and the
client puts a door sprite there, named after the exit. The player walks up to it
(within 1.0 cell) and chooses `INTERACT`; the client asks for a confirmation and
then sends the RFC command `MOVE <exit>`. The distance is only a comfort of this
client: the server accepts `MOVE <exit>` from anywhere, as the RFC says, so any
client can play.

```mermaid
sequenceDiagram
    participant P as Player
    participant C as Client
    participant S as Server
    P->>C: key w (walk)
    C->>C: State.Do: move with the local collider
    C-->>S: WALK x y (no reply, at most 5 per second)
    S-->>C: EVT ROOM POS other x y (other players)
    Note over S,C: Only if the server refuses the position:
    S-->>C: EVT ROOM POS you x y
    C->>C: State.Apply: snap back to the server position
```

### CLI client

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) (one `model`,
one `Update`, one `View`).

```
┌──────────────────────────────┬──────────────┐
│                              │ CHAT         │
│        3D VIEW               │              │
│                              ├────┬─────────┤
│                              │ GL │ input   │
├───────────────┬──────────────┴────┴─────────┤
│ COMMANDS      │ LOG            │ INFO       │
│ (cascade)     │                │ (status)   │
└───────────────┴────────────────┴────────────┘
```

- **Interface choice.** The CLI is a *friendly* client: the cascading menu builds
  the RFC command for you (it asks for each argument, with the possible values
  taken from the room), and the chat input also accepts a raw RFC command if it
  starts with `/` (for example `/WHO`). Both produce the same lines on the wire.
- Real-time events keep arriving while the player types or walks: the network
  runs in its own goroutines and feeds the Bubble Tea loop with messages.
- `TALK` opens a dialogue window that shows long answers page by page (`Enter` for the next page).
- If the server does not know `WALK`, the 3D view is hidden and the command menu
  takes its place (see [Protocol Implementation](#protocol-implementation)).

| Key | Action |
|---|---|
| `w` `a` `s` `d` / arrows | walk (forward, left, back, right) |
| `q` / `e` | turn left / right |
| `Space` | open the command menu (it holds `INTERACT`, the local door / item action) |
| `Enter` | chat / raw command input |
| `Tab` / `Shift+Tab` | change chat channel (global, room, group) |
| `Esc` | back to the game |
| `Ctrl+C` | quit |

### GUI client

The GUI is a **web page**. The toolkit is free in the subject, and a browser
gives us layout, buttons and a real chat window for little code. The page is
served by a small Go program (`cmd/gui`) that is also the network client.

```mermaid
flowchart LR
    B["Browser<br/>index.html, app.js, info.js,<br/>menu.js, keys.js, dialogue.js"]
    subgraph go["GUI program (Go)"]
        H["HTTP handlers"]
        BRG["Bridge<br/>owns world.State"]
    end
    B -->|"GET /events (SSE)"| H
    B -->|"POST /command, /action, /interact"| H
    B -->|"GET /frame.png"| H
    H --- BRG
    BRG <--> NL["netlink"]
    NL <--> SRV["TAP server"]
```

- The **Bridge** owns the state and applies every event. It publishes to every browser, with Server-Sent Events: `state` (a full snapshot), `log`, `chat`, `dialogue`, `confirm`, `view`, `ended`. A page that connects (or reconnects) starts with a full snapshot, so it never misses an event.
- The page is **embedded** in the Go binary (`embed`): there is nothing to install or serve besides the program.
- The page shows: the 3D view, chat (global, room and group lines are told apart), the journal, an INFO panel (room description, exits, players, NPCs, items with `Take`, `Talk`, `Attack` buttons, inventory with `Drop` and `Use`, counters of players in the room and on the server, health bar, group and invitations) and a command menu with every button of the subject.
- Items and NPCs show their **display name and their id**; the buttons send the id.
- `TALK` opens a dialogue window. `QUIT` or a lost server shows a "Disconnected" screen that stays after a page reload.
- **Security of the local bridge.** It listens on `127.0.0.1` only. `POST` requests must be JSON, must come from the page itself (`Origin` check) and are limited in size. A command name must match `^[A-Z]{1,16}$`, with at most 8 arguments of at most 200 bytes. The page never uses `innerHTML`: names and chat lines are inserted as text.
- **No `WALK` support:** the page hides the 3D view and moves the menu in its place.

> The web page contains a small amount of plain JavaScript (no framework, no build step).

### Extra tools

`tools/fakeserver` is a scripted TAP server (standard library only) used to try
the clients by hand: it replies with fixed, predictable answers, shows a fake
player (`ghost`) in the first room, relays `WALK` positions between clients, and
logs every line in and out. See [`tools/README.md`](tools/README.md).

---

## Protocol Implementation

The server and both clients follow RFC 42TAP: TCP, UTF-8, one message per line
ending with `\n`, replies `OK` / `ERR <code> <NAME>`, events `EVT <type> ...`.
The deviations below are **additions**, never changes of a command defined by
the RFC.

### Events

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
    ROOM --> R3["POS username x y  (extension)"]

    GLOBAL --> G1["CHAT username message"]

    GROUP --> P1["INVITE leader"]
    GROUP --> P2["JOIN username"]
    GROUP --> P3["LEAVE username"]
    GROUP --> P4["CHAT username message"]

    STATS --> S1["players=count (no name)"]
```

### Deviations and extensions

| # | Addition | Why | What happens without it |
|---|---|---|---|
| 1 | `WALK <x> <y>`: free movement inside a room. Never answered. | The RFC only has `MOVE` between rooms; a 3D view needs continuous positions. | A client detects it and plays with the menu only (see below). |
| 2 | `EVT ROOM POS <name> <x> <y>`: position of a player. Sent to the others, and to the walker when the server refuses a `WALK`. | Other players move on screen, and the server stays the authority. | Players are not drawn. |
| 3 | Entity events (proposed): `EVT ROOM ITEM SPAWN <id> <type> <x> <y>`, `EVT ROOM ITEM GONE <id>`, `EVT ROOM NPC SPAWN <id> <type> <x> <y>`, `EVT ROOM NPC GONE <id>`. Sent for every entity after each `LOOK` and when it changes (taken, dropped, killed). | `LOOK` only lists ids; sprites need positions. | Items and NPCs are only in the lists and menus, not in the 3D view. |
| 4 | `USE <item>`: use an item of the inventory (reply `OK used=<id>`). | The RFC has no way to use a health potion. | `ERR` shown in the journal; nothing else breaks. |
| 5 | Coordinates: `x` is the column and `y` the row of the room map; the centre of a cell is `(index + 0.5)`. | One convention for server, clients and world data. | — |

`MOVE <exit>` keeps its RFC meaning and works from anywhere in the room.

### `WALK` in detail

- Two decimals, absolute room coordinates. The server **never answers** with `OK` or `ERR`, so clients never wait for a reply and the replies to the other commands stay in order.
- The server validates the position (inside the room, not in a wall) and corrects with `EVT ROOM POS`.
- **Client rate limit:** at most 5 `WALK` per second (`walkEvery = 200 ms`). Between two sends only the newest position is kept (they are absolute, older ones are useless); the last position of a movement is always sent. A waiting `WALK` is cancelled by a `MOVE`, so it cannot reach the new room.
- The server drops the excess `WALK` silently (no `ERR 429`: a `WALK` never gets a reply).

### Interchangeable clients: servers without `WALK`

The subject asks for clients that work with the server of any group. A server
that does not know `WALK` answers each one with an error, which would shift the
reply matching of every following command. Our link therefore tests it once:

```mermaid
sequenceDiagram
    participant C as Client
    participant S as Server
    C->>S: WALK x y   (first one, at start)
    C->>S: WHO
    alt server knows WALK
        S-->>C: OK (the answer to WHO)
        Note over C: WALK supported: normal play
    else server does not know WALK
        S-->>C: ERR 400 UNKNOWN_COMMAND (the answer to WALK)
        S-->>C: OK (the answer to WHO)
        Note over C: WALK dropped from now on,<br/>3D view hidden, menu takes its place
    end
```

`WHO` always succeeds and comes right after the `WALK`, so the **first reply
received** tells whose it is: an `ERR` belongs to the `WALK`, an `OK` belongs to
the `WHO`. In the second case the client writes a warning in the journal, the
3D view is hidden, and `MOVE` through the menu (exits of the room) is how the
player changes room.

### Other client choices

- A reply the client cannot understand (another group's format) is shown as received in the journal instead of being hidden.
- `INTERACT` is a *local* menu entry, never sent: next to an item it becomes `TAKE <id>`, next to a door `MOVE <exit>` after confirmation.
- `TAKE` and `DROP` accept an id or a display name (what the player types, or the id sent by a button).
- The client removes control characters from anything it sends: a pasted newline can never become a second command.
- Names with spaces are refused locally (`CONNECT` takes one word).

---

## Group Contributions

| Member | Login | Responsibilities |
|---|---|---|
| Anatole | `anfarenc` | **3D rendering** (integration of the `rendu` engine, the `view` package), **client network layer** (`netlink`, the `protocol` command table, the `world` state), **CLI client**, **GUI client** (bridge and web page), the fake server and test tools, the Makefile, the `WALK` extension and its detection, tests of the client side. |
| David | `<login-david>` | **Server**: TCP sessions, RFC parser and replies, error codes, dispatcher, broadcasts, rate limiting, logging, protocol and server tests. |
| Shawn | `shapetit` | **Game logic and world design**: YAML world, rooms, items, NPCs and quests, game design document, item, combat and quest rules. |

Each member has commits in the repository; the history is organized in branches
(`main`, `dev`, `david` for the server, `CLI-GLI` for the clients,
`world_design` for the world).

---

## Building and Running

The build tool is a **Makefile** around the Go toolchain.

| Target | What it does |
|---|---|
| `make install` | download the Go modules |
| `make build` | compile the three programs in `bin/` |
| `make run-server` | run the server (`ADDR`, default `127.0.0.1:4242`) |
| `make run-client` | run the CLI client (`ADDR`, `NAME`) |
| `make run-client-gui` | run the GUI client and its page (`ADDR`, `NAME`, `LISTEN`, default `127.0.0.1:8080`) |
| `make run-fakeserver` | run the scripted test server |
| `make lint` | fail if a file is not formatted (`gofmt`), then run `go vet` |
| `make test` | run all the tests |
| `make clean` | remove `bin/` |

### Server

```bash
make run-server                      # listens on 127.0.0.1:4242
make run-server ADDR=0.0.0.0:4242    # visible from the network
```

### CLI client

```bash
make run-client NAME=alice
make run-client NAME=bob ADDR=192.168.1.20:4242     # a server of another group
```

Started without a server address the CLI runs against a local simulator. Run it
from the root of the repository.

### GUI client

```bash
make run-client-gui NAME=carol
# then open http://127.0.0.1:8080
```

The program connects to the server and serves the page on `LISTEN`. Keep it on
`127.0.0.1`: the page can send commands in your name.

Flags (without `make`): `-addr`, `-name`, `-listen`, `-conf` (3D scene).

---

## Testing

```bash
make lint      # gofmt + go vet
make test      # all the tests
go test -race ./...    # with the race detector
```

### Automated tests

| Package | What is tested |
|---|---|
| `protocol` | the line parser; the command table (no duplicates, valid arguments and sources) |
| `netlink` | handshake and errors (`NAME_IN_USE`), reply matching, translation of every reply and event, `WALK` coalescing and the detection of a server without `WALK`, using real TCP connections to small fake servers |
| `world` | state, movement and collisions, events |
| `view` | the 3D scene (entities created, moved, removed; cache) |
| `cli` | the model: menus, forms, confirmation, dialogue pages, chat, journal, status |
| `gui` | the bridge: events, follow-up requests, snapshots, SSE stream, command checks, origin check, frame route, movement and interaction routes |

### Testing the multiplayer part

1. Start a server (`make run-server`, or `make run-fakeserver`).
2. Start two or three clients with different names, in different terminals (CLI or GUI, mixed).
3. Check, on each client:
   - arrival and departure of a player (`EVT ROOM PRESENCE`), and the counter of players on the server (`EVT STATS`);
   - chat in the three channels: `GLOBAL` (everybody), `ROOM` (same room only), `GROUP` (group members only);
   - groups: `GROUP CREATE`, `GROUP INVITE <name>`, `GROUP JOIN <leader>`, `GROUP LEAVE`;
   - one player takes an item: it disappears for the others; he drops it: it comes back;
   - walking: the other player moves in the 3D view.
4. Try the same name twice: the second client gets `ERR 201 NAME_IN_USE`.
5. Close one client abruptly (kill the terminal): the others must keep working and the server must not stop.

You can also talk to the server by hand with raw commands:

```bash
nc 127.0.0.1 4242
OK hello proto=1
CONNECT alice
OK connected
LOOK
```

### Interoperability

The clients were also run against a server written by another group (public
repository). It does not know `WALK`: the clients detect it, hide the 3D view,
and play with the menu.

### Testing the clients without a server

```bash
make run-fakeserver       # scripted server with a fake player 'ghost'
make run-client
make run-client-gui
```

The fake server prints every line in and out, which is a good trace for a bug
report. Options (`-ghost`, `-ghostat`, `-echo`) are in [`tools/README.md`](tools/README.md).