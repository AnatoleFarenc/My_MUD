package gui

type view struct {
	Room      roomView `json:"room"`
	Inventory []string `json:"inventory"`
	HP        int      `json:"hp"`
	MaxHP     int      `json:"maxHp"`
	Condition string   `json:"condition"`
	Online    int      `json:"online"`
	Group     string   `json:"group"`
	Self      string   `json:"self"`
	Members   []string `json:"members"`
	Invites   []string `json:"invites"`
	NoWalk    bool     `json:"noWalk"`
}

type roomView struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
	Players     []string          `json:"players"`
	Items       []string          `json:"items"`
	NPCs        []string          `json:"npcs"`
}

type logLine struct {
	Text  string `json:"text"`
	Error bool   `json:"error"`
}

type chatLine struct {
	Scope string `json:"scope"`
	From  string `json:"from"`
	Text  string `json:"text"`
}

func list(s []string) []string {
	if s == nil {
		return []string{}
	}
	return append([]string{}, s...)
}

func (b *Bridge) snapshot() view {
	b.mu.Lock()
	defer b.mu.Unlock()
	st := b.state
	exits := map[string]string{}
	for dir, id := range st.Room.Exits {
		exits[dir] = id
	}
	return view{
		Room: roomView{
			ID: st.Room.ID, Name: st.Room.Name, Description: st.Room.Description,
			Exits: st.Room.Exits, Players: list(st.Room.Players), Items: st.Room.Items,
			NPCs: st.Room.NPCs,
		},
		Inventory: list(st.Inventory),
		HP:        st.HP, MaxHP: st.MaxHP, Condition: st.Condition, Online: st.Online,
		Group: st.Group, Self: b.self, Members: list(st.Members), Invites: list(st.Invites),
		NoWalk: st.NoWalk,
	}
}
