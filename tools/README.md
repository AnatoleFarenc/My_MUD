# fakeserver

A scripted TAP server for testing a client by hand. It answers the usual
commands with fixed replies, so a client can be used without typing the server
side in a terminal. It is **not** the real server (see `cmd/server`).

## Run

```
go run ./tools/fakeserver [-addr :4242] [-echo=false]
```

| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `:4242` | address to listen on |
| `-echo` | `true` | send our own `CHAT` back to the sender as an event |
| `-ghost` | `ghost` | name of a fake player always standing in the bakery (empty for none) |

Then start the client with `-addr localhost:4242 -name bob`. Every line in and
out is logged here (`<-` received, `->` sent).

## What it answers

`CONNECT`, `LOOK`, `MOVE`, `TAKE`, `DROP`, `INVENTORY`, `STATUS`, `WHO`, `TALK`,
`ATTACK`, `QUEST`, `QUESTS`, `GROUP`, `CHAT`, `WALK` (no reply) and `QUIT`. Anything else gets
`ERR 400 INVALID_COMMAND`. Details and replies are in the architecture README,
section "Testing tools".

World: `loc.bakery` (south to `loc.square`) with `item.herbs`,
`item.loaf_bread`, `npc.baker` and the player `alice`; `loc.square` (north to
`loc.bakery`) with `item.coin` and the hostile `npc.goblin`. Each connection has its own copy.

## Push events

Type a line in this terminal: it is sent as is to every connected client.

```
EVT ROOM PRESENCE ENTER bob
EVT ROOM PRESENCE LEAVE bob
EVT ROOM POS bob 3.5 2.0
EVT STATS players=5
EVT GLOBAL CHAT alice hello everyone
```

## Server-side commands

A line starting with `!` acts on the fake server itself and sends nothing to
the clients (they see it with `STATUS`; the RFC has no damage event):

```
!hurt 30     take 30 hit points from every client
!heal 30     give 30 hit points to every client (up to 100)
```

After a `!hurt` (or an `ATTACK`), `STATUS` reports `combat` for 6 seconds, then
`healthy` again.

## Limits

No `NAME_IN_USE` check, no `WALK` validation; combat and quests are a minimal script (one goblin, one quest).
Do not use it for latency or load figures: measure the real server instead.