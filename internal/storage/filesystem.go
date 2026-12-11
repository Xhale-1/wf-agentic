package storage

import (
	"encoding/json"
	"fmt"
	"github.com/Xhale-1/wf-agentic/core"
	"os"
	"path/filepath"
	"syscall"
)

type Filesystem struct{ Dir string }

func (s Filesystem) View(fn func(*core.Graph) error) error   { return s.access(false, fn) }
func (s Filesystem) Update(fn func(*core.Graph) error) error { return s.access(true, fn) }
func (s Filesystem) access(write bool, fn func(*core.Graph) error) error {
	if err := os.MkdirAll(s.Dir, 0755); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(s.Dir, ".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	mode := syscall.LOCK_SH
	if write {
		mode = syscall.LOCK_EX
	}
	if err = syscall.Flock(int(lock.Fd()), mode); err != nil {
		return err
	}
	path := filepath.Join(s.Dir, "graph.json")
	g := core.NewGraph()
	b, err := os.ReadFile(path)
	if err == nil {
		if err = json.Unmarshal(b, g); err != nil {
			return fmt.Errorf("invalid graph snapshot: %w", err)
		}
		if err = validateSnapshot(g); err != nil {
			return fmt.Errorf("invalid graph snapshot: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err = fn(g); err != nil || !write {
		return err
	}
	b, err = json.MarshalIndent(g, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(s.Dir, ".wf-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err = f.Write(b); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func validateSnapshot(g *core.Graph) error {
	if g.RootID == "" {
		if len(g.Issues) != 0 || len(g.Relations) != 0 {
			return fmt.Errorf("graph has data but no root issue")
		}
		// An empty snapshot can be initialized just like a missing snapshot.
		if g.Issues == nil {
			g.Issues = make(map[string]*core.Issue)
		}
		return nil
	}
	if g.Issues[g.RootID] == nil {
		return fmt.Errorf("root issue %q is missing", g.RootID)
	}

	for id, issue := range g.Issues {
		if issue == nil || issue.ID != id {
			return fmt.Errorf("invalid issue record %q", id)
		}
	}

	parents := make(map[string]string)
	children := make(map[string][]string)
	for _, relation := range g.Relations {
		if g.Issues[relation.From] == nil || g.Issues[relation.To] == nil {
			return fmt.Errorf("relation from %q to %q references a missing issue", relation.From, relation.To)
		}
		if relation.Type == core.ChildOf {
			if _, exists := parents[relation.From]; exists || relation.From == g.RootID {
				return fmt.Errorf("invalid parent for issue %q", relation.From)
			}
			parents[relation.From] = relation.To
			children[relation.To] = append(children[relation.To], relation.From)
		}
	}

	// With at most one parent per issue, a cycle cannot be reached from the root.
	reachable := []string{g.RootID}
	for i := 0; i < len(reachable); i++ {
		reachable = append(reachable, children[reachable[i]]...)
	}
	if len(reachable) != len(g.Issues) {
		return fmt.Errorf("graph contains issues outside the root hierarchy")
	}
	return nil
}
