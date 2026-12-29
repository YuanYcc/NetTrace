// Generate a network-free showcase for the UI preview. Never compiled into the desktop application.
package main

import (
	"encoding/json"
	"os"

	"nettrace/internal/app"
)

func main() {
	s := &app.Session{}
	info, e := s.Info()
	if e != nil {
		panic(e)
	}
	info.Platform = "windows"
	info.Distros = []string{"Ubuntu"}
	md, _ := s.Export("example", "md", false)
	named, _ := s.Export("example", "md", true)
	brief, _ := s.Export("example", "brief", false)
	namedBrief, _ := s.Export("example", "brief", true)
	json.NewEncoder(os.Stdout).Encode(map[string]any{"info": info, "item": s.Example(), "md": md, "named": named, "brief": brief, "namedBrief": namedBrief})
}
