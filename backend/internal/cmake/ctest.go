package cmake

import (
	"context"
	"encoding/json"

	"github.com/Lithe-IDEA/Lithe-core-rust/shared/plugins/sdk/go/lithe"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/msg"
	"github.com/Lithe-IDEA/lithe-plugin-cpp/internal/process"
)

func discover(ctx context.Context, dir string, env map[string]string) (out lithe.BuildDiscovery, err error) {
	result, err := process.Run(ctx, dir, env, "ctest", "--test-dir", "build", "--show-only=json-v1")
	if err != nil {
		return out, err
	}
	var doc struct{ Tests []struct{ Name string } }
	if result.ExitCode != 0 || json.Unmarshal([]byte(result.Output), &doc) != nil {
		return out, msg.Error("ctest.discoveryFailed", "Configure CMake before discovering tests.", "请先配置 CMake 再查找测试。")
	}
	for _, t := range doc.Tests {
		out.Tests = append(out.Tests, lithe.BuildTest{Suite: "CTest", Case: t.Name})
	}
	return out, nil
}
