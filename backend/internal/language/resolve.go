package language

import (
	"encoding/json"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/msg"
)

// The host owns process lifetime and workspace trust. Never run a project binary here.
func Resolve(raw json.RawMessage, _ *lithe.Context) (any, error) {
	var req struct {
		ServerID string
		Settings struct{ BackgroundIndex *bool }
	}
	if json.Unmarshal(raw, &req) != nil {
		return nil, msg.Error("launch.invalidRequest", "The language server launch request is invalid.", "语言服务启动参数无效。")
	}
	switch req.ServerID {
	case "c", "cpp":
	default:
		return nil, msg.Error("launch.unknownLanguage", "This language is not provided by C/C++ support.", "C/C++ 支持不提供这种语言。")
	}
	args := []string{"--log=error"}
	if enabled := req.Settings.BackgroundIndex; enabled != nil && !*enabled {
		args = append(args, "--background-index=false")
	} else {
		args = append(args, "--background-index")
	}
	return map[string]any{"executable": map[string]string{"kind": "tool", "tool": "clangd"}, "arguments": args}, nil
}
