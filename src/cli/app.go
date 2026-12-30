package cli

import (
	"fmt"
	"flag"
	"os"
	
	"tap/src/sim"
	"tap/src/netlink"
	"tap/src/view"
	"tap/src/protocol"
	"tap/src/world"

	tea "github.com/charmbracelet/bubbletea"
)

func openLink(addr, name string) (Link, error) {
	if addr == "" {
		return sim.New(sim.Default()), nil
	}
	l, err := netlink.Connect(addr, name)
	if err != nil {
		return nil, err
	}
	return l, nil
}

func Start() {
	addr := flag.String("addr", "", "server address host:port (empty = local simulator)")
	name := flag.String("name", "player", "username sent with CONNECT")
	flag.Parse()

	link, err := openLink(*addr, *name)
	if err != nil {
		fmt.Fprintln(os.Stderr, "connection failed:", err)
		os.Exit(1)
	}
	defer link.Close()

	scene, err := view.NewScene(defaultConfig)
	if err != nil {
		fmt.Fprintln(os.Stderr, "view:", err)
		os.Exit(1)
	}
	state := world.NewState(scene.Collider())
	for _, ev := range scene.Start() {
		state.Apply(ev)
	}
	commandMenu := comnandInMenu(protocol.Commands)
	initial := model{
		world: worldModel{scene: scene, state: state},
		link:  link,
		menu: menuModel{
			levels: []menuLevel{{items: commandMenu}},
		},
	}
	if _, err := tea.NewProgram(initial, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

}
