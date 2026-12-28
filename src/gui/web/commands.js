const COMMANDS = [
  { name: "INTERACT", local: true },
  { name: "WHO" },
  { name: "TAKE", source: "roomItems" },
  { name: "INVENTORY" },
  { name: "ATTACK", source: "npcs" },
  { name: "QUEST", source: "npcs" },
  { name: "QUIT" },
  { name: "LOOK" },
  {
    name: "GROUP",
    sub: [
      { name: "CREATE" },
      { name: "INVITE", source: "players" },
      { name: "JOIN", source: "invites" },
      { name: "LEAVE" },
    ],
  },
  { name: "DROP", source: "inventory" },
  { name: "TALK", source: "npcs" },
  { name: "STATUS" },
  { name: "QUESTS" },
  { name: "USE", source: "inventory" },
];