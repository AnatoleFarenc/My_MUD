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