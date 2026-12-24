# Integration report: netlink vs TAP server

- Date: 2026-12-24 12:37:24
- Commit: b2ceb21
- Target: external server (TAP_ADDR) (localhost:4242)
- Go: go1.27.4, 8 CPU, linux/amd64
- Duration: 23.087s

## Summary

| Scenario | Verdict | Key figure |
|---|---|---|
| S1 handshake | PASS | p50 219µs, max 859µs |
| S2 LOOK round trip | PASS | p50 58µs, max 229µs, 0 timeouts |
| S3 reply matching | PASS | 200/200 replies matched |
| S4 WALK cap | PASS | sent 30, delivered 15 (cap 17), last x 3.90/3.90 |
| S5 movement latency | PASS | p50 149.53ms, max 198ms, 0 lost |
| S6 server survives a flood | PASS (no limit yet) | alive=true, ERR=0, POS delivered 29/5000, observer dropped=true |
| S7 malformed input | PASS | 17 lines tried, server alive=true |
| S8 name rules | PASS | duplicate name rejected: true |
| S9 disconnect | PASS | seen=true in 1.193ms |
| S10 fan-out | PASS | 19/19 received, slowest 167ms |
| S11 realistic load | PASS | 20/20 players kept, POS per player min 380 / mean 380 (expected ~380) |

## S1. Handshake time (connect + CONNECT reply)

30 sequential connections: n=30 min=185µs p50=219µs p95=267µs max=859µs mean=246µs

## S2. Round trip of LOOK (send to reply)

300 sequential LOOK: n=300 min=46µs p50=58µs p95=83µs max=229µs mean=61µs, timeouts=0

## S3. Reply matching with WALK traffic in between

200 LOOK/INVENTORY alternating, 400 WALK in between: 200 replies checked, 0 mismatches

## S4. WALK cap (client at 10 WALK/s for 3 s, observed by a second player)

sent 30 WALK in 3.017s (9.9/s); the observer received 15 POS (5.0/s), allowed at most 17
last position seen: x=3.90 (expected 3.90)

## S5. Movement latency (WALK sent to POS seen by the other player)

20 isolated steps: n=20 min=147.531ms p50=149.53ms p95=150.278ms max=197.877ms mean=151.716ms, lost=0
The cap sends at most one WALK per 200 ms, so up to 200 ms of this delay is by design.

## S6. Server under a raw WALK flood (client cap bypassed)

5000 valid WALK lines written in 8ms (617785 lines/s), write error: <nil>
ERR lines received by the flooder: 0 (0 means no rate limit, issue #36)
POS events received by an observer that keeps reading: 29 of 5000; observer disconnected: true
LOOK from a new client after the flood: true in 1.042ms

Finding: the observer was disconnected by the server although it kept reading. The server closes a client as soon as its 64-line send queue is full at the moment of a broadcast (sendQueueSize in src/server/client.go), so one abusive client can disconnect the other players. A server-side limit (issue #36) would prevent it.

## S7. Malformed and unsupported input (one fresh connection per line)

| Line sent | First reply |
|---|---|
| `` | `ERR 400 INVALID_COMMAND` |
| `FOO` | `ERR 400 INVALID_COMMAND` |
| `WALK` | `(no reply)` |
| `WALK a b` | `(no reply)` |
| `WALK 1.00` | `(no reply)` |
| `WALK nan 1` | `(no reply)` |
| `MOVE` | `ERR 400 BAD_REQUEST` |
| `MOVE a b` | `ERR 400 BAD_REQUEST` |
| `LOOK extra` | `ERR 400 BAD_REQUEST` |
| `INVENTORY` | `OK []` |
| `TAKE` | `ERR 400 BAD_REQUEST` |
| `CHAT ROOM hi` | `ERR 400 INVALID_COMMAND` |
| `WHO` | `ERR 400 INVALID_COMMAND` |
| `GROUP CREATE` | `ERR 400 INVALID_COMMAND` |
| `STATUS` | `ERR 400 INVALID_COMMAND` |
| `QUIT` | `OK bye` |
| `AAAAAAAAAAAAAAAAAAAAAAAAAAAAAA...(70000 bytes)` | `(connection closed)` |

Server still answers after all of them: true

## S8. Connection rules

- second client with the same name: `server refused: 201 NAME_IN_USE`

| Sequence | Reply |
|---|---|
| `LOOK` before CONNECT | `ERR 400 NOT_AUTHENTICATED` |
| `CONNECT bad name` | `ERR 400 INVALID_USERNAME` |
| `CONNECT` + 300 characters | `ERR 400 INVALID_USERNAME` |
| `CONNECT t371c60` | `OK connected` |
| second `CONNECT` on the same connection | `ERR 400 ALREADY_AUTHENTICATED` |

## S9. Disconnection seen by the other players

abrupt close (no QUIT) seen by the observer: true after 1.193ms

## S10. One WALK broadcast to 20 players in the same room

19 of 19 listeners received the POS: n=19 min=166.275ms p50=166.806ms p95=167.372ms max=167.434ms mean=166.935ms

## S11. Realistic load: 20 players walking at the client's maximum rate for 4 s

20 players, each capped at 5 WALK/s for 4 s; expected about 380 POS per player
players disconnected: 0; POS received per player: min 380, mean 380
