package language

import (
	"encoding/json"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
)

// The host owns process lifetime and workspace trust. Never run a project binary here.
func Resolve(raw json.RawMessage, _ *lithe.Context) (any, error) {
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
