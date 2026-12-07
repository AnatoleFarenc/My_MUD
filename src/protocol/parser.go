package protocol

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func cheackHeader(cmd string) (Kind, error) {
	if cmd == "" {
		return 0, errors.New("empty line")
	}

	header, rest, _ := strings.Cut(cmd, " ")

	switch header {
	case "OK":
		return KindOK, nil
	case "ERR":
		code, _, _ := strings.Cut(rest, " ")
		if len(code) != 3 {
			return 0, errors.New("missing or invalid error code")
		}
		for _, c := range code {
			if c < '0' || c > '9' {
				return 0, errors.New("missing or invalid error code")
			}
		}
		return KindErr, nil
	case "EVT":
		if strings.TrimSpace(rest) == "" {
			return 0, errors.New("invalid event format")
		}

		return KindEvt, nil
	}
	return 0, errors.New("invalid header")
}

func Parse(cmd string) (Message, error) {
	kind, err := cheackHeader(cmd)
	if err != nil {
		return nil, err
	}
	_, content, _ := strings.Cut(cmd, " ")

	switch kind {
	case KindOK:
		return OKMsg{Data: content}, nil
	case KindErr:
		strCode, errorMessage, _ := strings.Cut(content, " ")
		intCode, err := strconv.Atoi(strCode)
		if err != nil {
			return nil, fmt.Errorf("invalide code: %w", err)
		}
		return ErrMsg{Code: intCode, Text: errorMessage}, nil

	case KindEvt:
		strEvtT, evtD, _ := strings.Cut(content, " ")
		evtT := EventType(strEvtT)
		
		if strings.TrimSpace(evtD) == "" {
			return nil, fmt.Errorf("event %q has no data", strEvtT)
		}

		names, ok := eventName[evtT]
		if !ok {
			return nil, fmt.Errorf("unknow event type: %s", strEvtT)
		}

		if len(names) == 0 {
			return EvtMsg{Type: evtT, Args: evtD}, nil
		}
		name, args, _ := strings.Cut(evtD, " ")
		if !slices.Contains(names, name) {
			return nil, fmt.Errorf("unknow event name: %s", name)
		}
		return EvtMsg{Type: evtT, Name: name, Args: args}, nil
	}
	return nil, errors.New("invalid message")
}
