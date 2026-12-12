package main

import (
	"encoding/json"
	"os"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
)

// The host owns process lifetime and workspace trust. Never run a project binary here.
func resolve(raw json.RawMessage, _ *lithe.Context) (any, error) {
	var req struct {
		ServerID string
		Settings struct{ BackgroundIndex *bool }
	}
	if json.Unmarshal(raw, &req) != nil {
		return nil, lithe.NewPluginError("launch.invalidRequest", "Invalid launch request / 启动参数无效")
	}
	switch req.ServerID {
	case "c", "cpp":
	default:
		return nil, lithe.NewPluginError("launch.unknownLanguage", "Unknown language / 未知语言")
	}
	args := []string{"--log=error"}
	if enabled := req.Settings.BackgroundIndex; enabled != nil && !*enabled {
		args = append(args, "--background-index=false")
	} else {
		args = append(args, "--background-index")
	}
	return map[string]any{"executable": map[string]string{"kind": "tool", "tool": "clangd"}, "arguments": args}, nil
}
func main() {
	backend := lithe.NewBackend("cpp-support").Version("0.0.1")
	if len(os.Args) == 2 && os.Args[1] == "--build" {
		registerBuild(backend)
		os.Exit(backend.Listen())
	}
	if err := backend.Function("launch.resolve", resolve); err != nil {
		os.Exit(1)
	}
	os.Exit(backend.Listen())
}
