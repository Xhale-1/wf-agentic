package storage
import "github.com/Xhale-1/wf-agentic/core"
type Store interface { View(func(*core.Graph) error) error; Update(func(*core.Graph) error) error }
