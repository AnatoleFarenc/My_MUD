package protocol

type ArgKind int

const (
	ArgWord = iota + 1
	ArgRest
	ArgEnum
)

type Source string

const (
	SourceExits     Source = "exits"
	SourceNPCs      Source = "npcs"
	SourcePlayers   Source = "players"
	SourceRoomItems Source = "room_items"
	SourceInventory Source = "inventory"
	SourceInvites   Source = "invites"
)

type Arg struct {
	Name     string
	Kind     ArgKind
	Values   []string
	Source   Source
	Optional bool
}

type Command struct {
	Name string
	Help string
	Args []Arg
	Sub  []Command
}

var direction = []string{"north", "south", "east", "west"}

var Commands = []Command{
	{
		Name: "CONNECT",
		Help: "Set the player name",
		Args: []Arg{{Name: "username", Kind: ArgWord}},
	},
	{
		Name: "LOOK",
		Help: "Descibe the current room",
	},
	{
		Name: "MOVE",
		Help: "Move to an adjacent room",
		Args: []Arg{
			{Name: "direction", Kind: ArgEnum, Values: direction, Source: SourceExits},
		},
	},
	{
		Name: "CHAT",
		Help: "Send a message to a channel",
		Args: []Arg{
			{Name: "scope", Kind: ArgEnum, Values: []string{"GLOBAL", "ROOM", "GROUP"}},
			{Name: "message", Kind: ArgRest},
		},
	},
	{
		Name: "WHO",
		Help: "Count the connected players",
	},
	{
		Name: "GROUP",
		Help: "Manage your group",
		Sub: []Command{
			{
				Name: "CREATE",
				Help: "Create a group",
			},
			{
				Name: "INVITE",
				Help: "Invite a player to your group",
				Args: []Arg{{Name: "username", Kind: ArgWord, Source: SourcePlayers}},
			},
			{
				Name: "JOIN",
				Help: "Join the group of a leader",
				Args: []Arg{{Name: "leader-name", Kind: ArgWord, Source: SourceInvites}},
			},
			{
				Name: "LEAVE",
				Help: "Leave your group",
			},
		},
	},
	{
		Name: "TAKE",
		Help: "Pick up an item of the room (ID or displayed name)",
		Args: []Arg{{Name: "item", Kind: ArgRest, Source: SourceRoomItems}},
	},
	{
		Name: "DROP",
		Help: "Drop an item in the room",
		Args: []Arg{{Name: "item", Kind: ArgRest, Source: SourceInventory}},
	},
	{
		Name: "INVENTORY",
		Help: "List the items you carry",
	},
	{
		Name: "TALK",
		Help: "Talk to an NPC",
		Args: []Arg{{Name: "npc", Kind: ArgRest, Source: SourceNPCs}},
	},
	{
		Name: "ATTACK",
		Help: "Attack a hostile NPC",
		Args: []Arg{{Name: "npc", Kind: ArgRest, Source: SourceNPCs}},
	},
	{
		Name: "STATUS",
		Help: "Show your health and combat state",
	},
	{
		Name: "QUEST",
		Help: "Ask an NPC for a quest",
		Args: []Arg{{Name: "npc", Kind: ArgRest, Source: SourceNPCs}},
	},
	{
		Name: "QUESTS",
		Help: "List your active and finished quests",
	},
	{
		Name: "QUIT",
		Help: "Close the connection",
	},
	{
		Name: "USE",
		Help: "Use an item of your inventory (extension of the RFC)",
		Args: []Arg{{Name: "item", Kind: ArgRest, Source: SourceInventory}},
	},
}
