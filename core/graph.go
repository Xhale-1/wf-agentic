package core
import ("fmt"; "strings"; "strconv")
type Status string
const (Todo Status="todo"; Active Status="active"; Done Status="done")
type RelationType string
const (ChildOf RelationType="child_of"; DependsOn RelationType="depends_on"; RelatedTo RelationType="related_to")
type Issue struct { ID, Name, Description string; Status Status }
type Relation struct { From, To string; Type RelationType }
type Graph struct { RootID string; Issues map[string]*Issue; Relations []Relation; Next int }
func NewGraph() *Graph { return &Graph{Issues:map[string]*Issue{}} }
func (g *Graph) CreateIssue(name string) *Issue { g.Next++; i:= &Issue{ID:strconv.Itoa(g.Next),Name:name,Status:Todo}; g.Issues[i.ID]=i; if g.RootID=="" {g.RootID=i.ID}; return i }
func (g *Graph) Children(id string) (out []*Issue) { for _,r:=range g.Relations {if r.Type==ChildOf && r.To==id {out=append(out,g.Issues[r.From])}}; return }
func (g *Graph) Parent(id string) *Issue {for _,r:=range g.Relations {if r.Type==ChildOf && r.From==id{return g.Issues[r.To]}};return nil}
func (g *Graph) AddRelation(from,to string,kind RelationType) error {
if g.Issues[from]==nil || g.Issues[to]==nil || from==to{return fmt.Errorf("invalid endpoints")}
for _,r:=range g.Relations {if r.From==from && r.To==to && r.Type==kind{return fmt.Errorf("duplicate relation")}}
switch kind {case ChildOf:
if from==g.RootID || g.Parent(from)!=nil{return fmt.Errorf("invalid parent")}
for p:=g.Issues[to];p!=nil;p=g.Parent(p.ID){if p.ID==from{return fmt.Errorf("hierarchy cycle")}}
for _,c:=range g.Children(to){if c.Name==g.Issues[from].Name{return fmt.Errorf("duplicate sibling")}}
case DependsOn:
seen:=map[string]bool{};var reaches func(string)bool; reaches=func(id string)bool{if id==from{return true};if seen[id]{return false};seen[id]=true;for _,r:=range g.Relations{if r.Type==DependsOn&&r.From==id&&reaches(r.To){return true}};return false};if reaches(to){return fmt.Errorf("dependency cycle")}
case RelatedTo: default:return fmt.Errorf("unknown relation")}
g.Relations=append(g.Relations,Relation{from,to,kind});return nil}
func (g *Graph) Find(path string)*Issue {p:=g.Issues[g.RootID];for _,name:=range strings.Split(strings.Trim(path,"/"),"/"){if name==""{continue};if p==nil{return nil};var n *Issue;for _,c:=range g.Children(p.ID){if c.Name==name{n=c;break}};p=n};return p}
func ValidName(s string)bool{return strings.TrimSpace(s)!=""&&!strings.ContainsAny(s,"/\r\n")&&s!="."&&s!=".."}
func (g *Graph) SetStatus(id string,s Status)error{if s!=Todo&&s!=Active&&s!=Done{return fmt.Errorf("invalid status")};if g.Issues[id]==nil{return fmt.Errorf("unknown issue")};g.Issues[id].Status=s;return nil}
