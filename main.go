package main
import ("fmt";"os";"github.com/Xhale-1/wf-agentic/internal/application";"github.com/Xhale-1/wf-agentic/internal/cli";"github.com/Xhale-1/wf-agentic/internal/storage")
func main(){dir:=os.Getenv("WF_DATA");if dir==""{dir="/data"};if err:=cli.Run(application.App{Store:storage.Filesystem{Dir:dir}},os.Args[1:],os.Stdout);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
