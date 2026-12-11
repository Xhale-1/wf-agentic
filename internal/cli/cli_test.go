package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Xhale-1/wf-agentic/internal/application"
	"github.com/Xhale-1/wf-agentic/internal/storage"
)

func TestWorkflow(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) (string, error) {
		var output bytes.Buffer
		app := application.App{Store: storage.Filesystem{Dir: dir}}
		err := Run(app, args, &output)
		return output.String(), err
	}
	steps := []struct {
		args []string
		want string
	}{
		{nil, "wf bootstrap: OK\n"},
		{[]string{"init", "Projects"}, ""},
		{[]string{"add", "/", "VPN"}, ""},
		{[]string{"add", "/VPN", "SSH"}, ""},
		{[]string{"add", "/VPN", "Check"}, ""},
		{[]string{"status", "/VPN/SSH", "done"}, ""},
		{[]string{"status", "/VPN/Check", "active"}, ""},
		{[]string{"status", "/VPN", "todo"}, ""},
		{[]string{"depends", "/VPN/Check", "/VPN/SSH"}, ""},
		{[]string{"tree"}, "○ Projects\n  ○ VPN\n    ✓ SSH\n    ● Check\n"},
		{[]string{"relations"}, "/VPN/Check depends on /VPN/SSH\n"},
	}
	for _, step := range steps {
		if got, err := run(step.args...); err != nil || got != step.want {
			t.Fatalf("%v = %q, %v; want %q", step.args, got, err, step.want)
		}
	}
	if got, err := run("--help"); err != nil || !strings.Contains(got, "wf depends PATH PREREQUISITE") {
		t.Fatalf("help = %q, %v", got, err)
	}

	snapshot := filepath.Join(dir, "graph.json")
	before, err := os.ReadFile(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"init", "Again"},
		{"add", "/missing", "Task"},
		{"add", "/VPN", "SSH"},
		{"add", "/VPN", "a/b"},
		{"status", "/VPN/SSH", "invalid"},
		{"status", "/missing", "done"},
		{"depends", "/VPN/Check", "/VPN/SSH"},
		{"depends", "/VPN/SSH", "/VPN/Check"},
		{"depends", "/VPN/SSH", "/VPN/SSH"},
		{"add", "/"},
		{"unknown"},
	} {
		if _, err := run(args...); err == nil {
			t.Errorf("%v unexpectedly succeeded", args)
		}
	}
	after, err := os.ReadFile(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("invalid commands modified graph.json")
	}
}

func TestCorruptSnapshots(t *testing.T) {
	for name, snapshot := range map[string]string{
		"malformed JSON": "{",
		"missing root":   `{"RootID":"1","Issues":{}}`,
		"missing child":  `{"RootID":"1","Issues":{"1":{"ID":"1"}},"Relations":[{"From":"2","To":"1","Type":"child_of"}]}`,
		"detached cycle": `{"RootID":"1","Issues":{"1":{"ID":"1"},"2":{"ID":"2"},"3":{"ID":"3"}},"Relations":[{"From":"2","To":"3","Type":"child_of"},{"From":"3","To":"2","Type":"child_of"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "graph.json")
			if err := os.WriteFile(path, []byte(snapshot), 0600); err != nil {
				t.Fatal(err)
			}
			app := application.App{Store: storage.Filesystem{Dir: dir}}
			for _, args := range [][]string{{"tree"}, {"add", "/", "Task"}} {
				var output bytes.Buffer
				err := Run(app, args, &output)
				if err == nil || !strings.Contains(err.Error(), "invalid graph snapshot") || output.Len() != 0 {
					t.Fatalf("%v = %q, %v; want a snapshot error", args, output.String(), err)
				}
			}
			got, err := os.ReadFile(path)
			if err != nil || string(got) != snapshot {
				t.Fatalf("snapshot after failed commands = %q, %v", got, err)
			}
		})
	}
}
