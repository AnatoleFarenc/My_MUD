package protocol
 
import (
	"strings"
	"testing"
)
 
// TestCommandsTable checks that every entry of the table is well formed.
// It does not depend on the number of commands, so adding one never breaks it.
func TestCommandsTable(t *testing.T) {
	seen := map[string]bool{}
 
	var check func(prefix string, c Command)
	check = func(prefix string, c Command) {
		full := prefix + c.Name
 
		if c.Name == "" || c.Name != strings.ToUpper(c.Name) || strings.ContainsAny(c.Name, " \t") {
			t.Errorf("%q: the name must be a non-empty upper case word", full)
		}
		if seen[full] {
			t.Errorf("%q: declared twice", full)
		}
		seen[full] = true
 
		if len(c.Args) > 0 && len(c.Sub) > 0 {
			t.Errorf("%q: a command has either Args or Sub, not both", full)
		}
 
		for i, a := range c.Args {
			if a.Name == "" {
				t.Errorf("%q: argument %d has no name", full, i)
			}
			switch a.Kind {
			case ArgWord, ArgRest:
				if len(a.Values) > 0 {
					t.Errorf("%q: %s has Values but is not an enum", full, a.Name)
				}
			case ArgEnum:
				if len(a.Values) == 0 {
					t.Errorf("%q: enum %s has no Values", full, a.Name)
				}
				if a.Source != "" {
					t.Errorf("%q: enum %s must not have a Source", full, a.Name)
				}
			default:
				t.Errorf("%q: argument %s has an invalid Kind", full, a.Name)
			}
			if a.Kind == ArgRest && i != len(c.Args)-1 {
				t.Errorf("%q: %s reads the rest of the line, so it must be last", full, a.Name)
			}
		}
 
		for _, s := range c.Sub {
			check(full+" ", s)
		}
	}
 
	for _, c := range Commands {
		check("", c)
	}
}
 