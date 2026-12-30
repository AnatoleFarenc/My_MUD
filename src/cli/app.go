package cli

import (
	"fmt"

	"tap/src/netlink"
	"tap/src/protocol"
	"tap/src/sim"
	"tap/src/view"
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

func Run(addr, name string) error {
	link, err := openLink(addr, name)
	if err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}
	defer link.Close()

	scene, err := view.NewScene(defaultConfig)
	if err != nil {
		return fmt.Errorf("view: %w", err)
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
	_, err = tea.NewProgram(initial, tea.WithAltScreen()).Run()
	return err
}
