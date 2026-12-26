package cli

import (
	"strings"
	"tap/src/world"
)

func rawRequest(text string) (world.Request, bool) {
	rest, ok := strings.CutPrefix(text, "/")
	if !ok || strings.HasPrefix(rest, "/") {
		return world.Request{}, false
	}
	name, args, _ := strings.Cut(strings.TrimSpace(rest), " ")
	if name == "" {
		return world.Request{}, false
	}
	req := world.Request{Name: strings.ToUpper(name)}
	if args = strings.TrimSpace(args); args != "" {
		req.Args = []string{args}
	}
	return req, true
}

func (m model) channelLabel() string {
	if strings.HasPrefix(string(m.chat.input), "/") {
		return "RAW"
	}
	return m.chatScope()
}
