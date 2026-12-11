package storage
import ("encoding/json";"os";"path/filepath";"syscall";"github.com/Xhale-1/wf-agentic/core")
type Filesystem struct{ Dir string }
func (s Filesystem) View(fn func(*core.Graph)error)error{return s.access(false,fn)}
func (s Filesystem) Update(fn func(*core.Graph)error)error{return s.access(true,fn)}
func (s Filesystem) access(write bool,fn func(*core.Graph)error)error{
if err:=os.MkdirAll(s.Dir,0755);err!=nil{return err}
lock,err:=os.OpenFile(filepath.Join(s.Dir,".lock"),os.O_CREATE|os.O_RDWR,0600);if err!=nil{return err};defer lock.Close()
mode:=syscall.LOCK_SH;if write{mode=syscall.LOCK_EX};if err=syscall.Flock(int(lock.Fd()),mode);err!=nil{return err}
path:=filepath.Join(s.Dir,"graph.json");g:=core.NewGraph();b,err:=os.ReadFile(path);if err==nil{if err=json.Unmarshal(b,g);err!=nil{return err}}else if !os.IsNotExist(err){return err}
if err=fn(g);err!=nil||!write{return err}
b,err=json.MarshalIndent(g,"","  ");if err!=nil{return err};f,err:=os.CreateTemp(s.Dir,".wf-");if err!=nil{return err};defer os.Remove(f.Name());defer f.Close()
if _,err=f.Write(b);err!=nil{return err};if err=f.Sync();err!=nil{return err};if err=f.Close();err!=nil{return err};return os.Rename(f.Name(),path)
}
